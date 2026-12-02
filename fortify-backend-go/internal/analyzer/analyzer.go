package analyzer

import (
	"encoding/json"
	"fmt"
)

// Disclaimer is stamped on every report: AI prose is guidance, scan facts win.
const Disclaimer = "AI-generated guidance — verify findings before acting; the scan results are the authoritative facts."

// severityScores is the deterministic rule table. The LLM never scores — it
// only explains/remediates/summarizes. Parity with Python SEVERITY_SCORES.
var severityScores = map[string]int{
	"sqli":           90,
	"sqli_boolean":   90,
	"path_traversal": 80,
	"exposed_path":   80,
	"xss":            75,
	"tls":            70,
	"missing_header": 50,
	"leaky_header":   15,
}

// secretPaths leak credentials/source — scored higher than a generic exposed
// path. Parity with Python SECRET_PATHS.
var secretPaths = map[string]bool{
	"/.env": true, "/.git/": true, "/backup": true, "/db_backup.sql": true,
}

// BuildPrompt mirrors Python build_prompt: the LLM gets the confirmed findings
// as ground truth and is told to produce prose only, never scores.
func BuildPrompt(findings []map[string]any) string {
	raw, _ := json.MarshalIndent(findings, "", "  ")
	return fmt.Sprintf(`You are a senior application security analyst reviewing the output of an automated web scan.

You are given a list of CONFIRMED findings that the scanner has already verified. Treat them as ground truth: analyze these and ONLY these. Never invent, infer, generalize, merge, or add any finding, host, parameter, or vulnerability that is not explicitly in the list — even if you suspect one exists.

CONFIRMED FINDINGS (JSON):
%s

TASK — for every finding, produce:
- "vulnerability": a short, specific name for the issue.
- "explanation": 1-2 sentences on what the weakness is and the concrete risk it creates for THIS application; reference the exact parameter/header/path from the finding. No filler.
- "remediation": a specific, actionable fix — name the exact header and value, config directive, query change, or code pattern. Never write vague advice like "sanitize input" or "follow best practices".

THEN produce:
- "summary": 2-3 sentences of plain executive language naming the most important risk and its impact.
- "priority_order": the vulnerability names, most urgent first (most severe and most easily exploited first).

HARD RULES:
- Report ONLY the confirmed findings above. Do not add, merge, or split them.
- Do NOT assign severity scores or risk levels — those are computed separately in code. Focus only on explanation, remediation, summary, and ordering.
- Output a SINGLE json object and nothing else: no text before or after, no markdown code fences.

Respond in EXACTLY this structure:
{
  "summary": "<2-3 sentences>",
  "findings": [
    { "vulnerability": "...", "explanation": "...", "remediation": "..." }
  ],
  "priority_order": ["...", "..."]
}`, string(raw))
}

// Analyze: extract findings in code -> score deterministically -> ask the LLM
// for prose only -> override with code scores. Empty findings skip the LLM
// entirely (nothing to invent) but still stamp provider/model. Parity with
// Python analyze().
func Analyze(results map[string]any, opts LLMOptions) (map[string]any, error) {
	findings := ExtractFindings(results)
	prov, model := ResolveProviderModel(opts.Provider, opts.Model)

	if len(findings) == 0 {
		return map[string]any{
			"overall_risk":   map[string]any{"score": 0, "level": "low"},
			"summary":        "No confirmed security findings were detected.",
			"findings":       []any{},
			"priority_order": []any{},
			"disclaimer":     Disclaimer,
			"provider":       prov,
			"model":          model,
		}, nil
	}

	scores := make([]int, len(findings))
	for i, f := range findings {
		scores[i] = ScoreFinding(f)
	}

	raw, err := GetLLMResponse(BuildPrompt(findings), opts)
	if err != nil {
		return nil, err
	}
	var assessment map[string]any
	if err := extractJSON(raw, &assessment); err != nil {
		return map[string]any{"error": "LLM returned invalid JSON", "raw": raw}, nil
	}
	// Finding #3: a literal `null` (or `[]`) response unmarshals to a nil map
	// without error; writing to a nil map below would panic and leave the scan
	// stuck in "analyzing" forever. Treat it as an empty object.
	if assessment == nil {
		assessment = map[string]any{}
	}

	// Override whatever the model emitted with our deterministic code scores —
	// the model provides prose only.
	if list, ok := assessment["findings"].([]any); ok {
		for i, item := range list {
			score := 30
			if i < len(scores) {
				score = scores[i]
			}
			if m, ok := item.(map[string]any); ok {
				m["severity"] = map[string]any{"score": score, "level": ScoreToLevel(score)}
			}
		}
	}
	overall := scores[0] // worst finding, not an average — parity with Python max()
	for _, s := range scores[1:] {
		if s > overall {
			overall = s
		}
	}
	assessment["overall_risk"] = map[string]any{"score": overall, "level": ScoreToLevel(overall)}
	assessment["disclaimer"] = Disclaimer
	assessment["provider"] = prov
	assessment["model"] = model
	return assessment, nil
}

func ScoreToLevel(score int) string {
	switch {
	case score >= 90:
		return "critical"
	case score >= 70:
		return "high"
	case score >= 40:
		return "medium"
	default:
		return "low"
	}
}

func ScoreFinding(f map[string]any) int {
	t, _ := f["type"].(string)
	score, ok := severityScores[t]
	if !ok {
		score = 30
	}
	if t == "leaky_header" {
		if v, ok := f["version"].(bool); ok && v {
			score += 10 // version leakage is worse than a generic leaky header
		}
	}
	if t == "exposed_path" {
		if p, ok := f["path"].(string); ok && secretPaths[p] {
			score += 10 // known secret paths are worse than a generic exposed path
		}
	}
	if score > 100 {
		score = 100
	}
	return score
}

// ExtractFindings pulls confirmed facts out of raw scan results in code — the
// grounding step that keeps the LLM honest. Parity with Python extract_findings:
// tls, headers, sensitive paths, and the four active checks. (Results arrive
// JSON-decoded from the store, so values are map[string]any / []any.)
func ExtractFindings(results map[string]any) []map[string]any {
	var findings []map[string]any

	// --- TLS ---
	if tls, ok := results["tls"].(map[string]any); ok {
		if v, _ := tls["cert_expired"].(bool); v {
			findings = append(findings, map[string]any{"type": "tls", "issue": "TLS certificate is expired"})
		}
		if v, has := tls["cert_valid"]; has && v == false {
			findings = append(findings, map[string]any{"type": "tls", "issue": "TLS certificate is invalid"})
		}
	}

	// --- Headers ---
	if hdrs, ok := results["headers"].(map[string]any); ok {
		if missing, ok := hdrs["missing_headers"].([]any); ok {
			for _, h := range missing {
				if s, ok := h.(string); ok {
					findings = append(findings, map[string]any{"type": "missing_header", "issue": "Missing security header: " + s})
				}
			}
		}
		leaky, _ := hdrs["leaky_headers"].(map[string]any)
		disclosures, _ := hdrs["version_disclosures"].(map[string]any)
		if disclosures == nil {
			disclosures = map[string]any{}
		}
		for name, val := range leaky {
			_, hasVersion := disclosures[name]
			findings = append(findings, map[string]any{
				"type":    "leaky_header",
				"issue":   fmt.Sprintf("Leaky header: %s = %v", name, val),
				"version": hasVersion,
			})
		}
	}

	// --- Sensitive paths (only genuinely exposed ones) ---
	if status, ok := results["status"].(map[string]any); ok {
		for path, info := range status {
			if m, ok := info.(map[string]any); ok {
				if exposed, _ := m["exposed"].(bool); exposed {
					findings = append(findings, map[string]any{
						"type":  "exposed_path",
						"issue": "Accessible sensitive path: " + path,
						"path":  path,
					})
				}
			}
		}
	}

	// --- Active checks ---
	for _, check := range []string{"sqli", "sqli_boolean", "xss", "path_traversal"} {
		if section, ok := results[check].(map[string]any); ok {
			if vuln, _ := section["vulnerable"].(bool); vuln {
				if list, ok := section["findings"].([]any); ok {
					for _, item := range list {
						param := ""
						if m, ok := item.(map[string]any); ok {
							param, _ = m["parameter"].(string)
						}
						findings = append(findings, map[string]any{
							"type":  check,
							"issue": fmt.Sprintf("%s vulnerability in parameter '%s'", check, param),
						})
					}
				}
			}
		}
	}

	if findings == nil {
		findings = []map[string]any{}
	}
	return findings
}
