// Package runner provides a thin, testable abstraction over running
// external commands. Tools never build shell strings; they call Run with
// an explicit argument array, so there is no shell injection surface.
package runner

import (
	"context"
	"errors"
	"os/exec"
	"time"
)

// Result is the outcome of running a command.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Runner executes commands. Production code uses Exec; tests use a fake.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (Result, error)
}

// Exec runs real commands with a timeout, via exec.CommandContext.
// It never involves a shell: name and args are passed directly to execve.
type Exec struct {
	Timeout time.Duration
}

const defaultTimeout = 10 * time.Second

func (e Exec) Run(ctx context.Context, name string, args ...string) (Result, error) {
	timeout := e.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Only fixed binaries are called by the tools; arguments are passed as an array, never through a shell.
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // G204: see above
	var stdout, stderr bufferCap
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	res := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	if err != nil {
		return res, err
	}
	return res, nil
}
