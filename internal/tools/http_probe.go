package tools

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const httpProbeTimeout = 5 * time.Second

// HTTPProbeInput is the input for the http_probe tool.
type HTTPProbeInput struct {
	URL string `json:"url" jsonschema:"URL to probe; host must be in the allowlist"`
}

// HTTPProbeOutput is the result of an http_probe call.
type HTTPProbeOutput struct {
	URL        string `json:"url"`
	StatusCode int    `json:"status_code"`
	LatencyMS  int64  `json:"latency_ms"`
}

func (h *Handlers) httpProbe(ctx context.Context, _ *mcp.CallToolRequest, in HTTPProbeInput) (*mcp.CallToolResult, HTTPProbeOutput, error) {
	u, err := url.Parse(in.URL)
	if err != nil {
		return nil, HTTPProbeOutput{}, fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, HTTPProbeOutput{}, fmt.Errorf("unsupported scheme %q, only http and https", u.Scheme)
	}
	if !h.cfg.AllowsHost(u.Host) {
		return nil, HTTPProbeOutput{}, fmt.Errorf("host %q is not in the allowlist", u.Host)
	}

	client := &http.Client{
		Timeout: httpProbeTimeout,
		// Redirects must not take the probe to a host outside the allowlist.
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			if !h.cfg.AllowsHost(r.URL.Host) {
				return fmt.Errorf("redirect to %q is not in the allowlist", r.URL.Host)
			}
			return nil
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, in.URL, nil)
	if err != nil {
		return nil, HTTPProbeOutput{}, fmt.Errorf("building request: %w", err)
	}

	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return nil, HTTPProbeOutput{}, fmt.Errorf("probing %s: %w", in.URL, err)
	}
	defer func() { _ = resp.Body.Close() }()

	return nil, HTTPProbeOutput{
		URL:        in.URL,
		StatusCode: resp.StatusCode,
		LatencyMS:  latency.Milliseconds(),
	}, nil
}
