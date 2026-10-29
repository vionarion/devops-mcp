package runner

import (
	"context"
	"strings"
)

// Rule answers a command whose program is Name and whose arguments
// contain every string in ArgsContain.
type Rule struct {
	Name        string   `yaml:"name"`
	ArgsContain []string `yaml:"args_contain"`
	Stdout      string   `yaml:"stdout"`
	Stderr      string   `yaml:"stderr"`
	ExitCode    int      `yaml:"exit_code"`
}

// Scripted is a Runner that never touches the system: it replays canned
// output from the first matching rule. Eval scenarios use it as a fixture host.
type Scripted struct {
	Rules []Rule
}

func (s Scripted) Run(_ context.Context, name string, args ...string) (Result, error) {
	joined := strings.Join(args, " ")
	for _, r := range s.Rules {
		if r.Name != name || !containsAll(joined, r.ArgsContain) {
			continue
		}
		return Result{Stdout: r.Stdout, Stderr: r.Stderr, ExitCode: r.ExitCode}, nil
	}
	return Result{ExitCode: 1, Stderr: name + ": not available on this host"}, nil
}

func containsAll(s string, parts []string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
