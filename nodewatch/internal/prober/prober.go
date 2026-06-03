// Package prober defines the probing abstraction and its implementations.
//
// A Prober knows how to check a single target and report back a Result.
// New probe types (gRPC, TCP, WebSocket, ...) only need to satisfy this
// interface to plug into the rest of the system.
package prober

import (
	"context"
	"time"
)

// Result is the outcome of a single probe.
type Result struct {
	Target  string
	Up      bool
	Latency time.Duration
	Err     error
}

// Prober checks the health of a single target.
type Prober interface {
	// Name returns the human-readable target name (used as a metric label).
	Name() string
	// Probe performs one health check, honoring the context deadline.
	Probe(ctx context.Context) Result
}
