# nodewatch

A lightweight node **health & latency monitor** written in Go.

`nodewatch` concurrently probes a configurable list of HTTP and JSON-RPC
endpoints, measures their latency, and exposes everything as Prometheus
metrics — ready to graph in Grafana. It ships with a one-command
`docker compose` stack (nodewatch + Prometheus + Grafana) and a
pre-provisioned dashboard.

It was built to monitor latency-sensitive distributed infrastructure such as
blockchain RPC nodes, where a `200 OK` is not enough: the JSON-RPC prober only
marks a node "up" if it returns a valid, error-free JSON-RPC response.

> _TODO: add a screenshot/GIF of the Grafana dashboard here — it's the single
> most effective thing on this page._

## Features

- Concurrent probing — one goroutine per target, coordinated with `context`.
- Two probe types out of the box: `http` and `jsonrpc` (e.g. `eth_blockNumber`).
- Prometheus metrics: latency histogram (p50/p99), up/down gauge, failure counter.
- Pluggable design: add a new probe type by implementing one small interface.
- Graceful shutdown on `SIGINT` / `SIGTERM`.
- Structured JSON logging via the standard library `log/slog`.
- `docker compose` stack with Prometheus + Grafana pre-wired.

## Quickstart (Docker)

```bash
cp config.example.yaml config.yaml   # edit your targets
cd deploy
docker compose up --build
```

Then open:

- Grafana dashboard: http://localhost:3000 (anonymous access enabled)
- Prometheus: http://localhost:9090
- Raw metrics: http://localhost:2112/metrics

## Run locally (without Docker)

```bash
go mod tidy        # fetch dependencies + generate go.sum
go run ./cmd/nodewatch -config config.yaml
```

## Configuration

```yaml
listen_addr: ":2112"

targets:
  - name: "example-http"
    type: "http"
    url: "https://example.com"
    interval: "10s"
    timeout: "5s"

  - name: "ethereum-sepolia-rpc"
    type: "jsonrpc"
    url: "https://ethereum-sepolia-rpc.publicnode.com"
    rpc_method: "eth_blockNumber"
    interval: "15s"
    timeout: "5s"
```

| Field        | Description                                          | Default          |
|--------------|------------------------------------------------------|------------------|
| `listen_addr`| Address the `/metrics` server listens on             | `:2112`          |
| `type`       | `http` or `jsonrpc`                                   | `http`           |
| `rpc_method` | JSON-RPC method (jsonrpc only)                        | `eth_blockNumber`|
| `interval`   | Time between probes                                   | `10s`            |
| `timeout`    | Per-probe timeout                                     | `5s`             |

## Metrics

| Metric                                | Type      | Labels   |
|---------------------------------------|-----------|----------|
| `nodewatch_probe_latency_seconds`     | Histogram | `target` |
| `nodewatch_probe_up`                  | Gauge     | `target` |
| `nodewatch_probe_failures_total`      | Counter   | `target` |

Example p99 query:

```promql
histogram_quantile(0.99,
  sum(rate(nodewatch_probe_latency_seconds_bucket[5m])) by (le, target))
```

## Architecture

```
                +----------------------+
config.yaml --> |  config.Load()       |
                +----------+-----------+
                           |
            one goroutine per target (ticker + context timeout)
                           |
                  +--------v---------+        Prober interface
                  |  runProbeLoop    |  --->  HTTPProber / JSONRPCProber
                  +--------+---------+
                           | updates
                  +--------v---------+
                  | Prometheus metrics|  <---- scraped by Prometheus
                  +--------+---------+              |
                           |                        v
                      /metrics  <------------- Grafana dashboard
```

The core abstraction is a single interface — adding a TCP, gRPC or WebSocket
probe means implementing it and nothing else:

```go
type Prober interface {
    Name() string
    Probe(ctx context.Context) Result
}
```

## Tests

```bash
go test ./...
```

## Roadmap

- [ ] Prometheus alert rules (e.g. p99 latency > 500ms, target down > 1m).
- [ ] TCP and WebSocket probers.
- [ ] Per-target concurrency limits and jitter.
- [ ] Expose build info / version metric.

## License

MIT — see [LICENSE](LICENSE).
