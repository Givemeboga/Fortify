package passive

import (
	"net/url"
)

// RunPassiveScan mirrors Python scanner/passive/runner.py: tls + headers +
// status, aggregated into the result map the dashboard and analyzer consume.
// Each probe is independent I/O, so the three run concurrently.
//
// NOTE: Assali's PR #50 also wires in Go-only passive checks (cookies, CORS,
// methods, security.txt, secrets) here. Those are add-ons, not parity, so they
// land in a later slice; this version stays 1:1 with the Python runner.
func RunPassiveScan(rawURL string) map[string]any {
	u, _ := url.Parse(rawURL)
	host := ""
	if u != nil {
		host = u.Hostname()
	}

	tlsCh := make(chan TLSResult, 1)
	headersCh := make(chan HeadersResult, 1)
	pathsCh := make(chan map[string]PathResult, 1)

	go func() { tlsCh <- ScanTLS(host) }()
	go func() { headersCh <- ScanHeaders(rawURL) }()
	go func() { pathsCh <- ScanPaths(rawURL) }()

	return map[string]any{
		"tls":     <-tlsCh,
		"headers": <-headersCh,
		"status":  <-pathsCh,
	}
}
