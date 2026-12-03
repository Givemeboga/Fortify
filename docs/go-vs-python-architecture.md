# Fortify Backend: Python → Go Architecture Comparison

> Record of the **completed** Python → Go backend migration (Model B —
> parity-first port). The backend now lives in
> [`fortify-backend-go/`](../fortify-backend-go/); the original Python backend
> has been removed. The port reproduced the Python behaviour exactly — verified
> by a live side-by-side diff (identical scan output on passive and active
> scans) — before Python was retired. This doc keeps the before/after
> comparison as a reference for how the two map onto each other.

---

## 1. The contract that did not change

The migration was an **internal rewrite**, not a redesign. Three things were
frozen so the React frontend and the stored data keep working untouched:

| Frozen contract | Detail |
|---|---|
| **HTTP endpoints** | `POST /scan`, `GET /scans`, `GET /scans/{id}`, `POST /scans/{id}/analyze`, `DELETE /scans/{id}` (the Go backend adds only a trivial `GET /healthz`) |
| **JSON shapes** | Every response body is byte-compatible (same keys, same nesting, `null` where Python emits `None`) |
| **SQLite schema** | Same `scans` table and columns — the Go backend opens the *existing* `fortify.db` |
| **Severity model** | Severity is scored **in code, deterministically**; the LLM writes prose only. This invariant is the heart of Fortify and is preserved exactly. |

The frontend needed **no change** to talk to the Go backend — it still calls
`http://localhost:8500`, which Go serves identically. Parity held.

---

## 2. Layer-by-layer mapping

| Concern | Python (original) | Go (now) |
|---|---|---|
| Web framework | FastAPI + Uvicorn | `net/http` (standard library) |
| Request/response models | Pydantic `BaseModel` | plain structs + `encoding/json` tags |
| Routing | decorators (`@app.post`) | `http.ServeMux` handlers |
| Background jobs | `BackgroundTasks` (threadpool) | **goroutines** (`go runAndStore(...)`) |
| HTTP client (scanner) | `requests` | shared `net/http` client (`internal/scanner/httpclient`) |
| TLS inspection | `ssl` + `socket` | `crypto/tls` + `net` |
| Persistence | `sqlite3` | `database/sql` + `modernc.org/sqlite` (pure-Go, no cgo) |
| JSON (store) | `json.dumps` / `json.loads` | `json.Marshal` / `json.Unmarshal` |
| Config files | `json` / text file reads | `//go:embed` (wordlists/payloads/signatures baked in) |
| Error signalling | exceptions (`try/except`) | **errors as values** (`if err != nil`) |
| Dynamic data | `dict[str, Any]` | **typed structs** (compile-checked) |
| Runtime artifact | interpreter + `requirements.txt` + `venv` | **one static binary** |

### File → package mapping (as built)

| Python (removed) | Go |
|---|---|
| `main.py` | `cmd/server/main.go` (entry) + `internal/api/server.go` (handlers) |
| `db.py` | `internal/db/db.go` |
| `scanner/passive/{tls,headers,status,runner}.py` | `internal/scanner/passive/` |
| `scanner/active/{sqli,xss,path_traversal,injector,runner}.py` | `internal/scanner/active/` (`traversal.go` + `util.go`) |
| `analyzer/analyzer.py` | `internal/analyzer/analyzer.go` (scoring + extract) |
| `analyzer/llm.py` | `internal/analyzer/llm.go` (ollama + gemini) |
| scanner result dicts | per-check structs in each `scanner` package (no single result file) |
| — (requests, shared) | `internal/scanner/httpclient/client.go` |

Module path: `github.com/Givemeboga/Fortify/fortify-backend-go`

---

## 3. Where the two genuinely differ

### 3.1 Data modelling — the biggest day-to-day change

Python passes **untyped dictionaries** end to end. A scanner returns a `dict`,
the DB JSON-dumps it, the analyzer `.get()`s keys out of it. Nothing checks the
shape until something reads a missing key at runtime.

```python
return {"tls_version": version, "cert_expired": is_expired, ...}   # shape is a convention
```

Go forces the shape to be **declared as a type**, checked by the compiler, with
struct tags fixing the JSON key names:

```go
type TLSResult struct {
    TLSVersion  *string `json:"tls_version"`   // *string → marshals to null when nil
    CertExpired *bool   `json:"cert_expired"`
    CertValid   *bool   `json:"cert_valid"`    // three-state: true / false / null (unknown)
    CipherSuite *string `json:"cipher_suite"`
}
```

Consequence: Python's `None` becomes a Go **pointer** (`*string`, `*bool`) so
"absent/unknown" still marshals to `null`. `cert_valid` is a pointer on purpose
— **review finding #1**: a non-pointer `bool` defaults to `false`, which would
report a *valid* cert as invalid whenever the check couldn't run. The three
states (valid / invalid / unknown) must survive to JSON.

> Another nil-shape trap handled here: a `nil` slice marshals to `null`, but the
> frontend expects `[]`. Result structs initialise empty slices (`[]string{}`)
> so e.g. `missing_headers` is always an array.

### 3.2 Concurrency — Go's main reason to exist here

Python runs background scans on a threadpool via FastAPI `BackgroundTasks`.
Go runs them as **goroutines** — lightweight, cheap, and the native idiom:

```go
go runAndStore(scanID, url, scanType)   // returns immediately, scan runs concurrently
```

Within a scan, the active checks probe parameters concurrently (one goroutine
per parameter, counters via `sync/atomic`). The catch the port had to handle:
SQLite allows one writer at a time — so the DB is opened once with **WAL mode**
+ `SetMaxOpenConns(1)`, serialising writes.

### 3.3 Error handling — exceptions vs values

Python wraps a scan in `try/except` and stores `{"error": str(e)}` on failure.
Go has no exceptions: every fallible call returns an `error` as its last value,
checked explicitly.

```go
results, err := runPassiveScan(url)
if err != nil {
    db.UpdateResults(id, map[string]any{"error": err.Error()}, "failed")
    return
}
```

Verbose, but the failure paths are visible rather than implicit. (The analyzer
also guards an LLM that returns `null`/`[]` JSON — **review finding #3** — so a
nil map can't panic and leave a scan stuck in "analyzing" forever.)

### 3.4 Deployment

| | Python | Go |
|---|---|---|
| Ship | source + interpreter + deps | one binary (`CGO_ENABLED=0 GOOS=linux go build`) |
| Start | `uvicorn main:app` | `./fortify` |
| Container | `python:3.x` base (~100s MB) | `distroless/static` (~10–20 MB) |
| Cold start | interpreter + imports | near-instant |

This is why Go was chosen for the cloud roadmap: a single, tiny, dependency-free
binary is far simpler to deploy and scale than a Python app with a virtualenv.

---

## 4. What stayed identical

- The **5 endpoints** and their request/response bodies.
- The **`scans` table** schema (the Go backend reads the same `fortify.db`).
- The **passive result shape** `{tls, headers, status}` and **active shape**
  `{sqli, sqli_boolean, xss, path_traversal}`.
- The **analyzer pipeline**: `extract_findings` → deterministic `score_finding`
  (same `SEVERITY_SCORES` map, same +10 bonuses, same 90/70/40 level
  thresholds, `overall = max`) → LLM for prose only → code overrides severity.
- **Providers**: `ollama` (`llama3.1:8b`, local default) and `gemini`
  (`gemini-3.6-flash`, cloud), stamped onto every completed analysis.
- The **consent gate** on active scans.

---

## 5. Fixes made during the port

The port was parity-first, but three code-review findings were fixed as the
relevant files landed (they are bugs in any language, not Go problems):

| # | Issue | Fix |
|---|---|---|
| 1 | `cert_valid` as a non-pointer `bool` reports an unknown cert as invalid | three-state `*bool` (null when the check can't run) |
| 3 | an LLM returning `null`/`[]` unmarshals to a nil map → panic → scan stuck "analyzing" | guard: treat a nil assessment as an empty object |
| 6 | boolean-blind SQLi oracle compared response **length** only (weak) | compare **content** + fetch TRUE twice for stability, **plus a reflection guard** (strip the echoed payload so pure reflection isn't mistaken for injection) |

The remaining findings (#2 SSRF-at-exec, #4 methods false-positive, #5
non-deterministic diff) lived only in features **beyond** the Python backend
(port scanner, Watchtower/scheduling, extra passive checks, extra LLM
providers). The migration deliberately stopped at **parity**, so those add-ons
were not ported and those findings are out of scope for this backend.

---

## 6. Trade-offs at a glance

**Go gained:** native concurrency, a single static binary, fast cold starts,
compile-time shape checking, trivial cloud/container deploys, lower memory.

**Python kept (in the now-removed backend):** faster iteration, less ceremony,
the richer security/ML ecosystem (`requests`, future ML libraries), and dynamic
dicts that are quicker to prototype with.

**Net:** none of the code-review blockers on the original Go PR were *Go*
problems — they were security issues that apply in any language. Go was the
right call specifically because Fortify's near-term roadmap is **cloud
deployment**, not machine learning.

---

## 7. Migration history (complete)

Ported in small reviewed slices, each a merge commit on `main` (authored to the
original Go-rewrite contributor), parity-first:

| Slice | PR | Scope | State |
|---|---|---|---|
| 1 | #52 | HTTP client + passive checks (tls / headers / status) | ✅ done |
| 2 | #53 | Active checks + runner (sqli, boolean, xss, path traversal) | ✅ done |
| 3 | #54 | Analyzer (scoring + LLM) + SQLite store | ✅ done |
| 4 | #55 | HTTP API handlers + wire `main` | ✅ done |
| 5 | #56 | Dockerfile + parity fixes (`final_url`, boolean reflection guard) | ✅ done |
| 6 | #57 | Live Go-vs-Python parity test, then cutover (Python removed) | ✅ done |

**Parity verification:** both backends were run in Docker against the same
targets and their normalised JSON compared — passive (against a public site)
and active (against a local deliberately-vulnerable app exercising SQLi, XSS,
and path traversal). Output matched; the only intended divergence was finding
#6's stronger boolean oracle.

> Build note: on the original Windows dev machine an Application Control (WDAC)
> policy blocks executables run from `%TEMP%` *and* from the project dir, so
> `go run` and a locally-built `.exe` both fail. The backend is built and run
> via **Docker** instead (`docker compose up --build`), which sidesteps the host
> policy and matches production. Static checks (`go build ./...`, `go vet ./...`,
> `gofmt -l`) run fine on the host.
