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

	"github.com/vionarion/devops-mcp/internal/config"
	"github.com/vionarion/devops-mcp/internal/runner"
	"github.com/vionarion/devops-mcp/internal/tools"
)

const commandTimeout = 10 * time.Second

func main() {
	configPath := flag.String("config", "config.yaml", "path to the allowlist config file")
	httpAddr := flag.String("http", "", "if set, serve streamable HTTP on this address instead of stdio (e.g. :8080)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("loading config: %v", err)
	}

	handlers := tools.New(runner.Exec{Timeout: commandTimeout}, cfg)

	impl := &mcp.Implementation{Name: "devops-mcp", Version: "0.1.0"}

	if *httpAddr == "" {
		server := mcp.NewServer(impl, nil)
		handlers.Register(server)
		if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
			log.Fatalf("server failed: %v", err)
		}
		return
	}

	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		server := mcp.NewServer(impl, nil)
		handlers.Register(server)
		return server
	}, nil)

	log.Printf("devops-mcp listening on %s (streamable HTTP)", *httpAddr)
	srv := &http.Server{
		Addr:              *httpAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("http server failed: %v", err)
	}
}
