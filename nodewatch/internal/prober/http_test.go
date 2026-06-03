package prober

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPProber_Up(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p := NewHTTPProber("test-up", srv.URL, 2*time.Second)
	res := p.Probe(context.Background())

	if !res.Up {
		t.Fatalf("expected target to be up, got err: %v", res.Err)
	}
	if res.Latency <= 0 {
		t.Fatalf("expected positive latency, got %v", res.Latency)
	}
	if res.Target != "test-up" {
		t.Fatalf("unexpected target name: %q", res.Target)
	}
}

func TestHTTPProber_DownOnBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	p := NewHTTPProber("test-500", srv.URL, 2*time.Second)
	res := p.Probe(context.Background())

	if res.Up {
		t.Fatal("expected target to be down on HTTP 500")
	}
	if res.Err == nil {
		t.Fatal("expected an error describing the bad status")
	}
}

func TestHTTPProber_DownOnUnreachable(t *testing.T) {
	// Port 0 is never listening, so this should fail fast.
	p := NewHTTPProber("test-unreachable", "http://127.0.0.1:0", 500*time.Millisecond)
	res := p.Probe(context.Background())

	if res.Up {
		t.Fatal("expected unreachable target to be down")
	}
}
