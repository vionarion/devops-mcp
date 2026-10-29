// Package metrics exposes Prometheus metrics for MCP tool calls: how often
// each tool is called, how often it fails and how long it takes.
package metrics

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/prometheus/client_golang/prometheus"
)

// Metrics holds the collectors; register them with Register.
type Metrics struct {
	calls    *prometheus.CounterVec
	duration *prometheus.HistogramVec
}

// New creates the collectors and registers them with reg.
func New(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		calls: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "devops_mcp_tool_calls_total",
			Help: "MCP tool calls by tool and result (ok, tool_error, protocol_error).",
		}, []string{"tool", "result"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "devops_mcp_tool_call_duration_seconds",
			Help:    "MCP tool call latency.",
			Buckets: prometheus.ExponentialBuckets(0.005, 2, 12),
		}, []string{"tool"}),
	}
	reg.MustRegister(m.calls, m.duration)
	return m
}

// Middleware records every tools/call handled by the server.
func (m *Metrics) Middleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		call, ok := req.(*mcp.CallToolRequest)
		if !ok || method != "tools/call" {
			return next(ctx, method, req)
		}
		tool := call.Params.Name
		start := time.Now()
		res, err := next(ctx, method, req)
		if err != nil {
			// Unknown tool names come from the client; keep label cardinality bounded.
			tool = "unknown"
		}
		m.duration.WithLabelValues(tool).Observe(time.Since(start).Seconds())
		m.calls.WithLabelValues(tool, outcome(res, err)).Inc()
		return res, err
	}
}

func outcome(res mcp.Result, err error) string {
	if err != nil {
		return "protocol_error"
	}
	if r, ok := res.(*mcp.CallToolResult); ok && r.IsError {
		return "tool_error"
	}
	return "ok"
}
