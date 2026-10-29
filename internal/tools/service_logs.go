package tools

import (
	"context"
	"fmt"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vionarion/devops-mcp/internal/redact"
)

const maxLogLines = 200

// ServiceLogsInput is the input for the service_logs tool.
type ServiceLogsInput struct {
	Name  string `json:"name" jsonschema:"systemd unit name, e.g. nginx.service"`
	Lines int    `json:"lines,omitempty" jsonschema:"number of trailing lines to return, max 200, default 50"`
	Since string `json:"since,omitempty" jsonschema:"journalctl --since value, e.g. '1 hour ago'"`
	User  bool   `json:"user,omitempty" jsonschema:"query a --user unit instead of a system unit"`
}

// ServiceLogsOutput is the result of a service_logs call.
type ServiceLogsOutput struct {
	Name  string   `json:"name"`
	Lines []string `json:"lines"`
}

func (h *Handlers) serviceLogs(ctx context.Context, _ *mcp.CallToolRequest, in ServiceLogsInput) (*mcp.CallToolResult, ServiceLogsOutput, error) {
	if !h.cfg.AllowsUnit(in.Name) {
		return nil, ServiceLogsOutput{}, fmt.Errorf("unit %q is not in the allowlist", in.Name)
	}

	lines := in.Lines
	if lines <= 0 {
		lines = 50
	}
	if lines > maxLogLines {
		lines = maxLogLines
	}

	args := []string{"-u", in.Name, "-n", strconv.Itoa(lines), "--no-pager", "-o", "short-iso"}
	if in.User {
		args = append(args, "--user")
	}
	if in.Since != "" {
		args = append(args, "--since", in.Since)
	}

	res, err := h.run.Run(ctx, "journalctl", args...)
	if err != nil {
		return nil, ServiceLogsOutput{}, fmt.Errorf("running journalctl: %w", err)
	}
	if res.ExitCode != 0 {
		return nil, ServiceLogsOutput{}, fmt.Errorf("journalctl exited %d: %s", res.ExitCode, redactLine(res.Stderr))
	}

	return nil, ServiceLogsOutput{
		Name:  in.Name,
		Lines: splitNonEmptyLines(redact.Text(res.Stdout)),
	}, nil
}
