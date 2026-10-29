package tools

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ServiceStatusInput is the input for the service_status tool.
type ServiceStatusInput struct {
	Name string `json:"name" jsonschema:"systemd unit name, e.g. nginx.service"`
	User bool   `json:"user,omitempty" jsonschema:"query a --user unit instead of a system unit"`
}

// ServiceStatusOutput is the result of a service_status call.
type ServiceStatusOutput struct {
	Name        string `json:"name"`
	ActiveState string `json:"active_state"`
	SubState    string `json:"sub_state"`
	Since       string `json:"since"`
	Restarts    int    `json:"restarts"`
}

var statusProps = []string{"ActiveState", "SubState", "ActiveEnterTimestamp", "NRestarts"}

func (h *Handlers) serviceStatus(ctx context.Context, _ *mcp.CallToolRequest, in ServiceStatusInput) (*mcp.CallToolResult, ServiceStatusOutput, error) {
	if !h.cfg.AllowsUnit(in.Name) {
		return nil, ServiceStatusOutput{}, fmt.Errorf("unit %q is not in the allowlist", in.Name)
	}

	args := []string{"show", in.Name, "--property=" + strings.Join(statusProps, ",")}
	if in.User {
		args = append([]string{"--user"}, args...)
	}
	res, err := h.run.Run(ctx, "systemctl", args...)
	if err != nil {
		return nil, ServiceStatusOutput{}, fmt.Errorf("running systemctl: %w", err)
	}
	if res.ExitCode != 0 {
		return nil, ServiceStatusOutput{}, fmt.Errorf("systemctl exited %d: %s", res.ExitCode, redactLine(res.Stderr))
	}

	out := parseSystemctlShow(res.Stdout)
	result := ServiceStatusOutput{
		Name:        in.Name,
		ActiveState: out["ActiveState"],
		SubState:    out["SubState"],
		Since:       out["ActiveEnterTimestamp"],
	}
	if n, err := strconv.Atoi(out["NRestarts"]); err == nil {
		result.Restarts = n
	}
	return nil, result, nil
}

// parseSystemctlShow parses the "Key=Value" lines produced by
// `systemctl show --property=...` into a map.
func parseSystemctlShow(out string) map[string]string {
	props := make(map[string]string)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		props[key] = value
	}
	return props
}
