// Package tools implements the MCP tools exposed by devops-mcp. Every
// tool is read-only, checks its target against an allowlist from
// internal/config, and never builds shell strings: all commands run
// through internal/runner with explicit argument arrays.
package tools

import (
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vionarion/devops-mcp/internal/config"
	"github.com/vionarion/devops-mcp/internal/redact"
	"github.com/vionarion/devops-mcp/internal/runner"
)

// Handlers holds the dependencies shared by all tool implementations.
type Handlers struct {
	run runner.Runner
	cfg *config.Config
}

// New creates a Handlers using the given command runner and allowlist config.
func New(run runner.Runner, cfg *config.Config) *Handlers {
	return &Handlers{run: run, cfg: cfg}
}

// readOnly tells MCP clients that no tool changes the system, so they can
// be auto-approved by agents that ask before side effects.
var readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true}

// Register adds every tool to server.
func (h *Handlers) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "service_status",
		Description: "Read the systemd state of a unit (ActiveState, SubState, since, restart count). Read-only.",
		Annotations: readOnly,
	}, h.serviceStatus)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "service_logs",
		Description: "Tail journalctl logs for a unit, up to 200 lines, with secrets redacted. Read-only.",
		Annotations: readOnly,
	}, h.serviceLogs)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "disk_usage",
		Description: "Report disk usage (df) for real filesystems, flagging any above 85% used. Read-only.",
		Annotations: readOnly,
	}, h.diskUsage)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "docker_ps",
		Description: "List Docker containers with status and health. Read-only; errors clearly if Docker is unavailable.",
		Annotations: readOnly,
	}, h.dockerPS)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "backup_check",
		Description: "Check the newest file in an allowlisted backup directory: age and size, OK or STALE against a max age.",
		Annotations: readOnly,
	}, h.backupCheck)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "http_probe",
		Description: "Probe an allowlisted URL and report status code and latency, 5s timeout. Read-only.",
		Annotations: readOnly,
	}, h.httpProbe)
}

// redactLine applies secret redaction and trims the result to a single
// reasonable line, so error messages can never leak credentials.
func redactLine(s string) string {
	s = redact.Text(strings.TrimSpace(s))
	if len(s) > 500 {
		s = s[:500] + "..."
	}
	return s
}

// splitNonEmptyLines splits s on newlines, dropping empty trailing lines.
func splitNonEmptyLines(s string) []string {
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		lines = append(lines, l)
	}
	return lines
}
