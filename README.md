<p align="center">
  <img src="assets/FortifyLogoCircle.png" alt="Fortify Logo" width="140" />
</p>

<h1 align="center">Fortify</h1>

<p align="center">
  <b>Open-source web application security scanner with AI-assisted analysis</b>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/go-1.27+-00ADD8?style=flat-square&logo=go" alt="Go 1.27+" />
  <img src="https://img.shields.io/badge/react-dashboard-61DAFB?style=flat-square&logo=react" alt="React" />
  <img src="https://img.shields.io/badge/docker-ready-2496ED?style=flat-square&logo=docker" alt="Docker" />
  <img src="https://img.shields.io/badge/license-MIT-green?style=flat-square" alt="License" />
</p>

<p align="center">
  <img src="assets/landing-hero.png" alt="Fortify — hold the wall" width="100%" />
</p>

> ✅ **Now running on Go.** Fortify's backend has been ported from Python (FastAPI) to **Go** — single-binary distribution, stronger scan concurrency, and a cloud-ready foundation. The port was done **parity-first** and verified against the original Python backend with a live side-by-side diff (identical scan output). Go is now the one backend; the frontend and API contract are unchanged.

---

## Table of Contents

- [Overview](#overview)
- [Screenshots](#screenshots)
- [Quick Start](#quick-start)
- [Usage](#usage)
- [How It Works](#how-it-works)
- [Project Structure](#project-structure)
- [Roadmap](#roadmap)
- [Responsible Use](#responsible-use)
- [Contributing](#contributing)
- [License](#license)

---

## Overview

**Fortify** is an open-source web application security tool that helps developers and security professionals find vulnerabilities and harden web apps. Three components work together:

| Component | Description | Status |
|---|---|---|
| **Scanner** | Python module testing for common issues (headers, TLS, misconfigurations, injections) | 🟢 Passive + active |
| **AI Analyzer** | Explains scanner findings and gives remediation, with severity **scored deterministically in code** — **local by default (Ollama)** so data stays on your machine; pluggable | 🟢 Complete |
| **Dashboard** | React + Tailwind gothic "Keep" console — a Command overview (stained-glass stat façade, severity rollup, threat & AI-model breakdowns), the Siege Log, Battle Reports, and provider settings | 🟢 Complete |

> ⚠️ **AI output is guidance, not ground truth.** The scanner's raw results are the authoritative facts, and the AI's explanations are a triage starting point — verify before acting. (Severity **scores are computed deterministically in code**, not by the LLM, so they don't drift between runs.)

---

## Screenshots

The gothic "Keep" console (v1.2.0), running live against the scanner and AI Analyzer.

**Command** — an at-a-glance overview: the stained-glass stat façade, a severity rollup, Threats sighted, and **The Scriptorium** (per-provider AI-report chart).

<p align="center">
  <img src="assets/shot-command.png" alt="Command — stained-glass stat façade, severity rollup, and the Scriptorium" width="90%" />
</p>

**Siege Log** — launch a passive/active scan (consent-gated) and browse the full scan table: status, severity chips, delete, pagination.

<p align="center">
  <img src="assets/shot-siegelog.png" alt="Siege Log — scan form and the scan table" width="90%" />
</p>

**Battle Report** — raw findings (TLS, headers, sensitive paths, injections) beside a grounded **AI risk analysis** (risk badge, per-finding severity, prioritized fixes).

<p align="center">
  <img src="assets/shot-report.png" alt="Battle Report — raw findings and AI analysis" width="90%" />
</p>

**Counsel (BYOK)** — run analysis on a **local model (Ollama)** so nothing leaves your machine, or bring your own **Gemini** key for cloud analysis.

<p align="center">
  <img src="assets/shot-settings.png" alt="Counsel — provider choice (Ollama / Gemini) and BYOK" width="90%" />
</p>

**Export PDF** — save any Battle Report as a clean, shareable document.

<p align="center">
  <img src="assets/shot-pdf.png" alt="Battle Report exported as a light-themed PDF" width="90%" />
</p>

<details>
<summary><b>🏰 See the landing page (design mock)</b></summary>

<br />

The medieval-fortress metaphor carried through the whole experience.

<p align="center">
  <img src="assets/landing-1.png" alt="Live scanner demo" width="90%" />
</p>
<p align="center"><i>See it defend — point Fortify at a URL and watch it probe the perimeter.</i></p>

<p align="center">
  <img src="assets/landing-3.png" alt="Three walls, one stronghold" width="90%" />
</p>
<p align="center"><i>Three walls, one stronghold — the Scanner, AI Analyzer, and Dashboard.</i></p>

<p align="center">
  <img src="assets/landing-4.png" alt="A bestiary of threats" width="90%" />
</p>
<p align="center"><i>A bestiary of threats — the classes of vulnerability Fortify is built to repel.</i></p>

<p align="center">
  <img src="assets/landing-5.png" alt="The siege log" width="90%" />
</p>
<p align="center"><i>The siege log — from a URL to a ranked, prioritized fix list.</i></p>

<p align="center">
  <img src="assets/landing-6.png" alt="Raise your own fort — free and open source" width="90%" />
</p>
<p align="center"><i>Free and open source — clone the pipeline and hold the walls in minutes.</i></p>

> The landing page is a design mock; the wired-up dashboard is shown in the [Screenshots](#screenshots) above.

</details>

---

## Quick Start

### Run with Docker (recommended)

The whole stack — backend, dashboard, and a persistent database — runs with one command. You only need [Docker Desktop](https://www.docker.com/products/docker-desktop/) (engine running).

```bash
docker compose up --build
```

Then open:

| Service | URL |
|---|---|
| **Dashboard** | http://localhost:5173 |
| Backend API | http://localhost:8500 |

- **AI analysis with Ollama** — run Ollama on your **host** (`ollama pull llama3.1:8b`). The backend container reaches it automatically via `host.docker.internal`; no config needed.
- **AI analysis with Gemini** — no `.env` required: pick the provider and paste your key in the dashboard's **Settings** (BYOK, stored in your browser).
- **Data persistence** — scans live in a named volume (`fortify-data`). `docker compose down` keeps them; `docker compose down -v` wipes for a clean reset.

<details>
<summary><b>Run locally without Docker</b></summary>

<br />

**Prerequisites:** Go 1.27+, Node.js, and (optional, for AI analysis) [Ollama](https://ollama.com) with `ollama pull llama3.1:8b`.

**1. Backend**

```bash
git clone https://github.com/Givemeboga/Fortify.git
cd Fortify/fortify-backend-go

go build -o fortify ./cmd/server
./fortify                          # Windows: .\fortify.exe
```

The API is at `http://localhost:8500`. The backend compiles to a single static binary — no interpreter or dependencies to install.

**2. Dashboard** (in a second terminal)

```bash
cd fortify-dashboard
npm install
npm run dev                        # http://localhost:5173
```

**3. Configuration (AI Analyzer)** — the LLM backend is chosen via env vars or the dashboard Settings. For a server-side default, copy the template:

```bash
cp fortify-backend-go/.env.example fortify-backend-go/.env
```

| Variable | Values | Meaning |
|---|---|---|
| `LLM_PROVIDER` | `ollama` (default) / `gemini` | Which LLM backend to use |
| `GEMINI_API_KEY` | your key | Required **only** for `gemini` (free key at [Google AI Studio](https://aistudio.google.com)) |

- **`ollama`** — local model; scan data never leaves your machine.
- **`gemini`** — sends results to Google's API; sharper output, but data leaves the machine. Opt-in, bring-your-own-key.

`.env` is gitignored — **never commit your API key.** The dashboard also sends a key per request (BYOK), falling back to `.env`.

</details>

---

## Usage

Prefer the [Quick Start](#quick-start) to run the full app. For scripting or API use:

<details>
<summary><b>As a Go package</b></summary>

<br />

From within the module (`fortify-backend-go`):

```go
package main

import (
	"encoding/json"
	"fmt"

	"github.com/Givemeboga/Fortify/fortify-backend-go/internal/scanner/passive"
)

func main() {
	result := passive.RunPassiveScan("https://example.com")
	out, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(out))
}
```

Returns a nested structure with `tls`, `headers`, and `status` sections — ready to store, serve, or analyze.

</details>

<details>
<summary><b>Over the HTTP API</b></summary>

<br />

With the backend running (see Quick Start), scans run in the background — the request returns an ID immediately and you poll for the result:

```bash
# start a scan (returns an id immediately)
curl -X POST http://localhost:8500/scan \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com"}'
# → {"id": "a7Kp9wQ...", "status": "pending"}

# retrieve the result by that id
curl http://localhost:8500/scans/a7Kp9wQ...
```

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/scan` | Start a background scan (`scan_type`: `passive` default, or `active`); returns the scan ID |
| `GET` | `/scans` | List all scans (newest first) |
| `GET` | `/scans/{id}` | Retrieve one scan (`404` if not found) |
| `POST` | `/scans/{id}/analyze` | Run the AI Analyzer on a completed scan (`404`/`409` as applicable) |
| `DELETE` | `/scans/{id}` | Delete a scan |

Scan IDs are unguessable strings (not sequential), and invalid URLs / unknown `scan_type` values are rejected with `422` at the API boundary.

</details>

---

## How It Works

<details>
<summary><b>Scanner, backend, AI Analyzer, and dashboard — the full breakdown</b></summary>

<br />

### Passive scanner (read-only, safe)

- **TLS** — protocol version, certificate expiry/validity, cipher suite
- **Headers** — missing defensive headers, present headers, leaky headers (with **software + version extracted** when disclosed, e.g. `Server: nginx/1.18.0` → `nginx 1.18.0`), redirect chain
- **Sensitive paths** — probes common exposed paths (`/.env`, `/.git/`, `/admin`, …). Exposure is judged by **content signals** (content-type + body fingerprints), not a bare `200`, so sites that return real pages for those paths don't false-positive; public-by-design paths (`robots.txt`) are excluded.

### Active scanner (injection-based, opt-in & consent-gated)

Injects payloads into each URL query parameter and reports the vulnerable parameter, the triggering payload, the matched signal, and scan-health counters (`requests_made`, `errors`) so a failed scan is never mistaken for a clean one:

- **SQL injection** — **error-based** (a payload makes the response leak a database error signature) *and* **boolean-based blind** (compares a TRUE vs FALSE condition and flags a parameter when the two responses differ meaningfully — catching injections that leak no error).
- **Cross-site scripting (XSS)** — injects a **unique per-scan token** and flags a parameter when it's reflected **unescaped** (exact-match, so escaped reflections are cleared and pre-existing page content can't trigger a false positive).
- **Path traversal** — flags a parameter when a `../` payload leaks system-file contents (e.g. `/etc/passwd`).

### Go backend

Scans run as background goroutines; results persist to **SQLite** with a full create → update → retrieve lifecycle (nested result stored as JSON). Scan IDs are **unguessable strings** to prevent enumeration/IDOR. AI analysis also runs in the background, with its status persisted so the dashboard can poll and survive refreshes. The whole backend compiles to a **single static binary** (no interpreter or dependencies to ship).

### AI Analyzer (grounded)

Turns raw scan facts into an interpreted risk report: overall risk score/level, plain-language summary, per-finding severity + remediation, and a prioritized fix order. It runs on a **local LLM via [Ollama](https://ollama.com)** by default (data never leaves your machine); a **cloud option (Google Gemini)** is available opt-in, BYOK, from Counsel. Each report records which **provider and model** produced it, which the Command dashboard's Scriptorium aggregates.

To stay trustworthy, the analyzer is **grounded** and the numbers are **deterministic**: findings are extracted from the scan results **in code** first, and each is assigned a severity **score and level by a fixed rule table in code** (with context bumps — e.g. a version-disclosing header scores higher than a bare one; an exposed `.env` higher than a generic path). The LLM is asked only to *explain, remediate, and summarize* the confirmed findings — **never to score or invent** them. It runs at **temperature 0**, so the same scan yields the same report every time. Every report carries a verify-before-acting disclaimer.

### Dashboard (React + Tailwind) — the "Keep" theme

A medieval/gothic operator console — carved-stone panels, hand-inked icons, a layered stone backdrop, and a collapsible sidebar:

- **Command** — an at-a-glance overview: a stained-glass **stat façade** (patrols run / targets watched / reports drafted), a **severity rollup**, a **Threats sighted** breakdown by vulnerability class, and **The Scriptorium** — a 7-day **candle chart** of AI reports that splits by provider (Ollama burns blue, Gemini orange, side by side on days with both) alongside the most-used model and its share.
- **Siege Log** — the scan form (passive/active toggle + an explicit **consent gate** for active scans) above the full scan table (status, severity chips, delete, pagination).
- **Battle Report** — raw findings beside an animated **AI analysis** panel; analysis runs non-blocking, exports to **PDF**, and the view is URL-routed (refresh/back work).
- **Counsel** — choose **Local · Ollama** vs **Cloud · Gemini** and supply your own key (BYOK); the sidebar footer shows the active provider and its privacy posture.

</details>

---

## Project Structure

<details>
<summary><b>Directory tree</b></summary>

<br />

```
Fortify/
├── assets/                      # Static assets (logo, images, screenshots)
├── docker-compose.yml           # One-command full stack
├── fortify-backend-go/          # Go backend & scanner logic (single static binary)
│   ├── Dockerfile
│   ├── go.mod
│   ├── cmd/server/main.go       # Entry point (net/http on :8500)
│   └── internal/
│       ├── api/                 # HTTP handlers + routing (server.go)
│       ├── db/                  # SQLite data layer (scan persistence)
│       ├── analyzer/            # AI risk analysis — analyzer.go + llm.go (Ollama/Gemini)
│       └── scanner/
│           ├── httpclient/      # Shared HTTP client
│           ├── passive/         # Read-only checks (tls, headers, status, runner)
│           ├── active/          # Injection checks (sqli, xss, traversal, runner)
│           └── {passive,active}/config/   # Wordlists, payloads, signatures (embedded)
├── fortify-dashboard/           # React + Tailwind frontend (Vite)
│   ├── Dockerfile
│   └── src/
│       ├── App.jsx              # Layout, shared state, hash routing
│       ├── index.css            # Tailwind theme tokens + carved-stone material
│       └── components/          # Sidebar, Overview (Command), StainedGlassFacade,
│                                #   ScanForm, SiegeLog, BattleReport, Settings (Counsel), icons/
├── LICENSE
└── README.md
```

</details>

---

## Roadmap

Fortify is built in phases. This table reflects the **actual** current state.

| Phase | Scope | Status |
|---|---|---|
| **1 — Scanner core** | Passive (TLS, headers, sensitive paths) + active (SQLi, XSS, path traversal) | ✅ Done |
| **2 — Backend + DB** | SQLite storage + Go (net/http) endpoints | ✅ Done |
| **3 — AI Analyzer** | Grounded LLM risk scoring & remediation (Ollama + Gemini) | ✅ Done |
| **4 — Dashboard** | Command, Battle Report, Settings (BYOK) | ✅ Done |
| **5 — Polish** | Docker, PDF export, hardening (unguessable IDs, non-blocking analysis, URL routing), demo | ✅ Done |
| **6 — Keep UI** (v1.2.0) | Gothic console: Command overview dashboard, stained-glass façade, Scriptorium (per-provider AI-report chart), Siege Log / Counsel split, collapsible sidebar | ✅ Done |
| **7 — Go backend** | Port the backend from Python/FastAPI to **Go** (parity-first), for single-binary distribution + a cloud-ready base | ✅ Done |

See the [open issues](https://github.com/Givemeboga/Fortify/issues) for what's next (deeper scanner coverage, auto-analyze, notifications, scale).

---

## Responsible Use

Fortify is intended for **authorized security testing only**. Only scan systems you **own** or have **explicit written permission** to test. Unauthorized scanning may be illegal under computer-misuse laws (e.g. the CFAA in the US and equivalents elsewhere). You are solely responsible for how you use this tool.

---

## Contributing

Contributions are welcome! See **[CONTRIBUTING.md](CONTRIBUTING.md)** for the full guide.

**In short:** never commit directly to `main` — every change goes through its own branch (`feat/…`, `fix/…`, `docs/…`) and a pull request.

---

## License

Licensed under the [MIT License](LICENSE) © 2026 Youssef Ben Chaouacha.
