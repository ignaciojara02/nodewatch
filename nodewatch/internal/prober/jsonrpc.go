package prober

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// JSONRPCProber sends a JSON-RPC 2.0 request to a node (e.g. an Ethereum-style
// endpoint) and considers the target "up" only if it gets a valid, error-free
// JSON-RPC response. This makes it suitable for monitoring blockchain nodes,
// where a 200 OK alone does not mean the node is actually healthy.
type JSONRPCProber struct {
	name   string
	url    string
	method string
	client *http.Client
}

// NewJSONRPCProber builds a JSONRPCProber. If method is empty it defaults to
// "eth_blockNumber", a cheap, universally-supported call on EVM nodes.
func NewJSONRPCProber(name, url, method string, timeout time.Duration) *JSONRPCProber {
	if method == "" {
		method = "eth_blockNumber"
	}
	return &JSONRPCProber{
		name:   name,
		url:    url,
		method: method,
		client: &http.Client{Timeout: timeout},
	}
}

// Name implements Prober.
func (p *JSONRPCProber) Name() string { return p.name }

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

// Probe implements Prober.
func (p *JSONRPCProber) Probe(ctx context.Context) Result {
	start := time.Now()

	payload, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  p.method,
		Params:  []any{},
	})
	if err != nil {
		return Result{Target: p.name, Up: false, Err: err}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(payload))
	if err != nil {
		return Result{Target: p.name, Up: false, Err: err}
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return Result{Target: p.name, Up: false, Latency: latency, Err: err}
	}
	defer resp.Body.Close()

	var rpcResp rpcResponse
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return Result{Target: p.name, Up: false, Latency: latency, Err: fmt.Errorf("decode rpc response: %w", err)}
	}
	if rpcResp.Error != nil {
		return Result{
			Target:  p.name,
			Up:      false,
			Latency: latency,
			Err:     fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message),
		}
	}

	return Result{Target: p.name, Up: true, Latency: latency}
}
