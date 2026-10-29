package tools

import (
	"context"
	"strings"

	"github.com/vionarion/devops-mcp/internal/runner"
)

// fakeRunner returns a canned result for commands matching a key built
// from the program name and args, so tests never touch the real system.
type fakeRunner struct {
	results map[string]runner.Result
}

func newFakeRunner() *fakeRunner {
	return &fakeRunner{results: make(map[string]runner.Result)}
}

func (f *fakeRunner) set(name string, args []string, res runner.Result) {
	f.results[key(name, args)] = res
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) (runner.Result, error) {
	if res, ok := f.results[key(name, args)]; ok {
		return res, nil
	}
	return runner.Result{ExitCode: 127, Stderr: "fakeRunner: no stub for " + key(name, args)}, nil
}

func key(name string, args []string) string {
	return name + " " + strings.Join(args, " ")
}
