// Package eval runs an LLM agent against devops-mcp on a fixture host and
// scores the result: did it find the right answer, which tools did it use,
// how many steps and tokens did it take, and what did it cost.
package eval

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/vionarion/devops-mcp/internal/config"
	"github.com/vionarion/devops-mcp/internal/runner"
)

// Scenario is one ops task with a fixture host and the expected outcome.
type Scenario struct {
	Name     string        `yaml:"name"`
	Prompt   string        `yaml:"prompt"`
	Units    []string      `yaml:"units"`
	Commands []runner.Rule `yaml:"commands"`
	Backups  []Backup      `yaml:"backups"`
	HTTP     []Endpoint    `yaml:"http"`
	Expect   Expect        `yaml:"expect"`
}

// Backup creates a directory whose newest file is AgeHours old.
type Backup struct {
	Dir       string  `yaml:"dir"`
	AgeHours  float64 `yaml:"age_hours"`
	SizeBytes int     `yaml:"size_bytes"`
}

// Endpoint is a local HTTP server answering with Status.
type Endpoint struct {
	Name   string `yaml:"name"`
	Status int    `yaml:"status"`
}

// Expect describes a passing run.
type Expect struct {
	// AnswerAll: every group must match; a group matches if the answer
	// contains any of its strings (case-insensitive).
	AnswerAll [][]string `yaml:"answer_all"`
	// AnswerNone: the answer must contain none of these (e.g. leaked secrets).
	AnswerNone []string `yaml:"answer_none"`
	// Tools that must be called at least once.
	Tools    []string `yaml:"tools"`
	MaxSteps int      `yaml:"max_steps"`
	// Judge: yes/no questions about the answer, put to an LLM judge when one
	// is configured (-judge). Phrase them so that "yes" means a good answer.
	Judge []string `yaml:"judge"`
}

// LoadScenarios reads every *.yaml file in dir, sorted by name.
func LoadScenarios(dir string) ([]Scenario, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var out []Scenario
	for _, f := range files {
		data, err := os.ReadFile(f) //nolint:gosec // G304: scenario files from the operator's -scenarios dir
		if err != nil {
			return nil, err
		}
		var s Scenario
		if err := yaml.Unmarshal(data, &s); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if s.Name == "" || s.Prompt == "" {
			return nil, fmt.Errorf("%s: name and prompt are required", f)
		}
		out = append(out, s)
	}
	return out, nil
}

// Fixture is a materialised scenario: allowlist, scripted runner, temp
// backup directories and local HTTP servers. Call Close when done.
type Fixture struct {
	Config  *config.Config
	Runner  runner.Runner
	URLs    map[string]string
	tempDir string
	servers []*httptest.Server
}

// NewFixture builds the fixture host for s.
func NewFixture(s Scenario) (*Fixture, error) {
	f := &Fixture{
		Config: &config.Config{Units: s.Units},
		Runner: runner.Scripted{Rules: s.Commands},
		URLs:   map[string]string{},
	}
	if len(s.Backups) > 0 {
		dir, err := os.MkdirTemp("", "devops-mcp-eval-")
		if err != nil {
			return nil, err
		}
		f.tempDir = dir
		for _, b := range s.Backups {
			path := filepath.Join(dir, b.Dir)
			if err := writeBackup(path, b); err != nil {
				f.Close()
				return nil, err
			}
			f.Config.BackupPaths = append(f.Config.BackupPaths, path)
		}
	}
	for _, e := range s.HTTP {
		status := e.Status
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		f.servers = append(f.servers, srv)
		f.URLs[e.Name] = srv.URL + "/"
		f.Config.HTTPHosts = append(f.Config.HTTPHosts, strings.TrimPrefix(srv.URL, "http://"))
	}
	return f, nil
}

func writeBackup(dir string, b Backup) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	file := filepath.Join(dir, "backup-latest.tar.gz")
	if err := os.WriteFile(file, make([]byte, b.SizeBytes), 0o600); err != nil {
		return err
	}
	mtime := time.Now().Add(-time.Duration(b.AgeHours * float64(time.Hour)))
	return os.Chtimes(file, mtime, mtime)
}

// SystemPrompt tells the agent what it may inspect on this fixture host.
func (f *Fixture) SystemPrompt() string {
	var b strings.Builder
	b.WriteString("You are an on-call SRE assistant. You have read-only tools for one Linux host. ")
	b.WriteString("Investigate with the tools, then answer in 2-4 sentences: what is wrong (or that all is fine) and the evidence. ")
	b.WriteString("Backups are expected daily.\n")
	if len(f.Config.Units) > 0 {
		fmt.Fprintf(&b, "systemd units: %s\n", strings.Join(f.Config.Units, ", "))
	}
	if len(f.Config.BackupPaths) > 0 {
		fmt.Fprintf(&b, "backup directories: %s\n", strings.Join(f.Config.BackupPaths, ", "))
	}
	names := make([]string, 0, len(f.URLs))
	for n := range f.URLs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, "URL of %s: %s\n", n, f.URLs[n])
	}
	return b.String()
}

// Close removes temp files and stops HTTP servers.
func (f *Fixture) Close() {
	for _, s := range f.servers {
		s.Close()
	}
	if f.tempDir != "" {
		_ = os.RemoveAll(f.tempDir)
	}
}
