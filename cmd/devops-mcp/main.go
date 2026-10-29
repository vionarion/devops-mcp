// Command devops-mcp is a read-only MCP server that gives an AI agent
// safe, auditable access to basic infrastructure status: systemd units,
// disk usage, Docker containers, backup freshness and HTTP health.
//
// Every tool is read-only by design. Targets (units, backup paths, HTTP
// hosts) must be listed in the YAML config passed via -config; anything
// else is refused. See config.example.yaml.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/vionarion/devops-mcp/internal/config"
	"github.com/vionarion/devops-mcp/internal/metrics"
	"github.com/vionarion/devops-mcp/internal/runner"
	"github.com/vionarion/devops-mcp/internal/tools"
)

const commandTimeout = 10 * time.Second

func main() {
	configPath := flag.String("config", "config.yaml", "path to the allowlist config file")
	httpAddr := flag.String("http", "", "if set, serve streamable HTTP on this address instead of stdio (e.g. :8080)")
	metricsAddr := flag.String("metrics", "", "if set, serve Prometheus metrics on this address at /metrics (e.g. 127.0.0.1:9090)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("loading config: %v", err)
	}

	handlers := tools.New(runner.Exec{Timeout: commandTimeout}, cfg)

	impl := &mcp.Implementation{Name: "devops-mcp", Version: "0.2.0"}

	reg := prometheus.NewRegistry()
	m := metrics.New(reg)
	newServer := func() *mcp.Server {
		server := mcp.NewServer(impl, nil)
		server.AddReceivingMiddleware(m.Middleware)
		handlers.Register(server)
		return server
	}

	if *metricsAddr != "" {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
		go serve(*metricsAddr, mux)
	}

	if *httpAddr == "" {
		server := newServer()
		if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatalf("server failed: %v", err)
		}
		return
	}

	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return newServer()
	}, nil)

	log.Printf("devops-mcp listening on %s (streamable HTTP)", *httpAddr)
	serve(*httpAddr, handler)
}

func serve(addr string, handler http.Handler) {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("http server on %s failed: %v", addr, err)
	}
}
