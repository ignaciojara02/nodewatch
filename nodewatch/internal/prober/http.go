package prober

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// HTTPProber probes a target with a plain HTTP GET and treats any 2xx/3xx
// status code as "up".
type HTTPProber struct {
	name   string
	url    string
	client *http.Client
}

// NewHTTPProber builds an HTTPProber with the given per-request timeout.
func NewHTTPProber(name, url string, timeout time.Duration) *HTTPProber {
	return &HTTPProber{
		name:   name,
		url:    url,
		client: &http.Client{Timeout: timeout},
	}
}

// Name implements Prober.
func (p *HTTPProber) Name() string { return p.name }

// Probe implements Prober.
func (p *HTTPProber) Probe(ctx context.Context) Result {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url, nil)
	if err != nil {
		return Result{Target: p.name, Up: false, Err: err}
	}

	resp, err := p.client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return Result{Target: p.name, Up: false, Latency: latency, Err: err}
	}
	defer resp.Body.Close()

	up := resp.StatusCode >= 200 && resp.StatusCode < 400
	var probeErr error
	if !up {
		probeErr = fmt.Errorf("unexpected status code %d", resp.StatusCode)
	}

	return Result{Target: p.name, Up: up, Latency: latency, Err: probeErr}
}
