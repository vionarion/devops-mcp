package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DockerPSInput is the (empty) input for the docker_ps tool.
type DockerPSInput struct{}

// DockerContainer describes one container's state.
type DockerContainer struct {
	Name   string `json:"name"`
	Image  string `json:"image"`
	Status string `json:"status"`
	State  string `json:"state"`
}

// DockerPSOutput is the result of a docker_ps call.
type DockerPSOutput struct {
	Containers []DockerContainer `json:"containers"`
}

// dockerPSFormat requests one JSON object per line from the Docker CLI,
// so we never have to parse free-form table output.
const dockerPSFormat = `{{json .}}`

func (h *Handlers) dockerPS(ctx context.Context, _ *mcp.CallToolRequest, _ DockerPSInput) (*mcp.CallToolResult, DockerPSOutput, error) {
	res, err := h.run.Run(ctx, "docker", "ps", "--all", "--format", dockerPSFormat)
	if err != nil {
		return nil, DockerPSOutput{}, fmt.Errorf("docker is not available: %w", err)
	}
	if res.ExitCode != 0 {
		return nil, DockerPSOutput{}, fmt.Errorf("docker ps exited %d: %s", res.ExitCode, redactLine(res.Stderr))
	}

	containers, err := parseDockerPS(res.Stdout)
	if err != nil {
		return nil, DockerPSOutput{}, fmt.Errorf("parsing docker ps output: %w", err)
	}
	return nil, DockerPSOutput{Containers: containers}, nil
}

type dockerPSLine struct {
	Names  string `json:"Names"`
	Image  string `json:"Image"`
	Status string `json:"Status"`
	State  string `json:"State"`
}

func parseDockerPS(out string) ([]DockerContainer, error) {
	var containers []DockerContainer
	for _, line := range splitNonEmptyLines(out) {
		var raw dockerPSLine
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			return nil, err
		}
		containers = append(containers, DockerContainer{
			Name:   raw.Names,
			Image:  raw.Image,
			Status: raw.Status,
			State:  raw.State,
		})
	}
	return containers, nil
}
