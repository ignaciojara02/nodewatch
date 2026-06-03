// Command nodewatch is a lightweight node health & latency monitor.
//
// It probes a configurable list of HTTP / JSON-RPC endpoints concurrently
// (one goroutine per target), measures latency, and exposes the results as
// Prometheus metrics on /metrics. It shuts down cleanly on SIGINT/SIGTERM.
package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/ignaciojara02/nodewatch/internal/config"
	"github.com/ignaciojara02/nodewatch/internal/metrics"
	"github.com/ignaciojara02/nodewatch/internal/prober"
)

func main() {
	cfgPath := flag.String("config", "config.yaml", "path to the YAML config file")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		logger.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	// Root context cancelled on SIGINT/SIGTERM — this is what triggers a
	// graceful shutdown across every goroutine.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// One probe loop per target, all sharing the same cancellation context.
	var wg sync.WaitGroup
	for _, t := range cfg.Targets {
		p := buildProber(t)
		wg.Add(1)
		go func(t config.Target, p prober.Prober) {
			defer wg.Done()
			runProbeLoop(ctx, logger, t, p)
		}(t, p)
	}

	// HTTP server exposing /metrics and /healthz.
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	srv := &http.Server{Addr: cfg.ListenAddr, Handler: mux}
	go func() {
		logger.Info("metrics server listening", "addr", cfg.ListenAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("metrics server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received, draining...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
	}

	wg.Wait()
	logger.Info("stopped cleanly")
}

// buildProber selects the right Prober implementation for a target.
func buildProber(t config.Target) prober.Prober {
	switch t.Type {
	case "jsonrpc":
		return prober.NewJSONRPCProber(t.Name, t.URL, t.RPCMethod, t.Timeout.Std())
	default:
		return prober.NewHTTPProber(t.Name, t.URL, t.Timeout.Std())
	}
}

// runProbeLoop probes a single target on a fixed interval until ctx is done.
func runProbeLoop(ctx context.Context, logger *slog.Logger, t config.Target, p prober.Prober) {
	ticker := time.NewTicker(t.Interval.Std())
	defer ticker.Stop()

	doProbe := func() {
		probeCtx, cancel := context.WithTimeout(ctx, t.Timeout.Std())
		defer cancel()

		res := p.Probe(probeCtx)
		metrics.ProbeLatency.WithLabelValues(res.Target).Observe(res.Latency.Seconds())

		if res.Up {
			metrics.ProbeUp.WithLabelValues(res.Target).Set(1)
		} else {
			metrics.ProbeUp.WithLabelValues(res.Target).Set(0)
			metrics.ProbeFailures.WithLabelValues(res.Target).Inc()
			logger.Warn("probe failed", "target", res.Target, "err", res.Err)
		}
	}

	doProbe() // probe immediately instead of waiting one full interval
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			doProbe()
		}
	}
}
