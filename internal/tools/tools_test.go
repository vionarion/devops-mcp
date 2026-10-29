package tools

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vionarion/devops-mcp/internal/config"
	"github.com/vionarion/devops-mcp/internal/runner"
)

func testConfig() *config.Config {
	return &config.Config{
		Units:       []string{"nginx.service"},
		BackupPaths: []string{}, // filled per-test with TempDir
		HTTPHosts:   []string{},
	}
}

func TestServiceStatusRefusesUnknownUnit(t *testing.T) {
	h := New(newFakeRunner(), testConfig())
	_, _, err := h.serviceStatus(context.Background(), nil, ServiceStatusInput{Name: "unknown.service"})
	if err == nil {
		t.Fatal("expected error for unit not in allowlist")
	}
}

func TestServiceStatusParsesOutput(t *testing.T) {
	fr := newFakeRunner()
	fr.set("systemctl", []string{"show", "nginx.service", "--property=ActiveState,SubState,ActiveEnterTimestamp,NRestarts"}, runner.Result{
		Stdout: "ActiveState=active\nSubState=running\nActiveEnterTimestamp=Thu 2026-10-29 10:00:00 UTC\nNRestarts=2\n",
	})
	h := New(fr, testConfig())

	_, out, err := h.serviceStatus(context.Background(), nil, ServiceStatusInput{Name: "nginx.service"})
	if err != nil {
		t.Fatalf("serviceStatus: %v", err)
	}
	if out.ActiveState != "active" || out.SubState != "running" || out.Restarts != 2 {
		t.Errorf("unexpected output: %+v", out)
	}
}

func TestServiceLogsRedactsSecrets(t *testing.T) {
	fr := newFakeRunner()
	fr.set("journalctl", []string{"-u", "nginx.service", "-n", "50", "--no-pager", "-o", "short-iso"}, runner.Result{
		Stdout: "line one\npassword=TopSecret123\nline three\n",
	})
	h := New(fr, testConfig())

	_, out, err := h.serviceLogs(context.Background(), nil, ServiceLogsInput{Name: "nginx.service"})
	if err != nil {
		t.Fatalf("serviceLogs: %v", err)
	}
	joined := strings.Join(out.Lines, "\n")
	if strings.Contains(joined, "TopSecret123") {
		t.Errorf("secret leaked in output: %q", joined)
	}
	if !strings.Contains(joined, "[REDACTED]") {
		t.Errorf("expected redaction marker, got: %q", joined)
	}
}

func TestServiceLogsRefusesUnknownUnit(t *testing.T) {
	h := New(newFakeRunner(), testConfig())
	_, _, err := h.serviceLogs(context.Background(), nil, ServiceLogsInput{Name: "unknown.service"})
	if err == nil {
		t.Fatal("expected error for unit not in allowlist")
	}
}

func TestParseDFFlagsHighUsage(t *testing.T) {
	out := "Filesystem     1K-blocks      Used Available Use% Mounted on\n" +
		"/dev/sda1       10000000   9000000    900000  91% /\n" +
		"/dev/sda2       10000000   1000000   8900000  11% /data\n"

	fs, err := parseDF(out)
	if err != nil {
		t.Fatalf("parseDF: %v", err)
	}
	if len(fs) != 2 {
		t.Fatalf("expected 2 filesystems, got %d", len(fs))
	}
	if !fs[0].AboveWarn {
		t.Errorf("expected / to be above warn threshold: %+v", fs[0])
	}
	if fs[1].AboveWarn {
		t.Errorf("expected /data to be below warn threshold: %+v", fs[1])
	}
}

func TestParseDockerPS(t *testing.T) {
	out := `{"Names":"web","Image":"nginx:1.27","Status":"Up 2 hours","State":"running"}` + "\n" +
		`{"Names":"db","Image":"postgres:16","Status":"Up 2 hours (healthy)","State":"running"}` + "\n"

	containers, err := parseDockerPS(out)
	if err != nil {
		t.Fatalf("parseDockerPS: %v", err)
	}
	if len(containers) != 2 || containers[0].Name != "web" || containers[1].Image != "postgres:16" {
		t.Errorf("unexpected containers: %+v", containers)
	}
}

func TestBackupCheckOKAndStale(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "backup.tar.gz")
	if err := os.WriteFile(file, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{BackupPaths: []string{dir}}
	h := New(newFakeRunner(), cfg)

	_, out, err := h.backupCheck(context.Background(), nil, BackupCheckInput{Path: dir, MaxAgeHours: 24})
	if err != nil {
		t.Fatalf("backupCheck: %v", err)
	}
	if out.Status != "STALE" {
		t.Errorf("expected STALE, got %q", out.Status)
	}

	_, out, err = h.backupCheck(context.Background(), nil, BackupCheckInput{Path: dir, MaxAgeHours: 72})
	if err != nil {
		t.Fatalf("backupCheck: %v", err)
	}
	if out.Status != "OK" {
		t.Errorf("expected OK, got %q", out.Status)
	}
}

func TestBackupCheckRefusesUnknownPath(t *testing.T) {
	h := New(newFakeRunner(), testConfig())
	_, _, err := h.backupCheck(context.Background(), nil, BackupCheckInput{Path: "/not/allowed", MaxAgeHours: 24})
	if err == nil {
		t.Fatal("expected error for path not in allowlist")
	}
}

func TestHTTPProbeRefusesUnknownHost(t *testing.T) {
	h := New(newFakeRunner(), testConfig())
	_, _, err := h.httpProbe(context.Background(), nil, HTTPProbeInput{URL: "http://evil.example.com/"})
	if err == nil {
		t.Fatal("expected error for host not in allowlist")
	}
}

func TestHTTPProbeSucceedsForAllowedHost(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()

	u, _ := splitHostPort(srv.URL)
	cfg := &config.Config{HTTPHosts: []string{u}}
	h := New(newFakeRunner(), cfg)

	_, out, err := h.httpProbe(context.Background(), nil, HTTPProbeInput{URL: srv.URL})
	if err != nil {
		t.Fatalf("httpProbe: %v", err)
	}
	if out.StatusCode == 0 {
		t.Errorf("expected a non-zero status code, got %+v", out)
	}
}

// splitHostPort extracts the host:port allowlist entry from a test server URL.
func splitHostPort(rawURL string) (string, error) {
	return strings.TrimPrefix(strings.TrimPrefix(rawURL, "http://"), "https://"), nil
}

func TestHTTPProbeRefusesRedirectOutsideAllowlist(t *testing.T) {
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer evil.Close()
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, evil.URL, http.StatusFound)
	}))
	defer front.Close()

	frontURL, _ := url.Parse(front.URL)
	h := New(newFakeRunner(), &config.Config{HTTPHosts: []string{frontURL.Host}})
	if _, _, err := h.httpProbe(context.Background(), nil, HTTPProbeInput{URL: front.URL}); err == nil {
		t.Fatal("expected redirect to a non-allowlisted host to be refused")
	}
}

func TestHTTPProbeRefusesNonHTTPScheme(t *testing.T) {
	h := New(newFakeRunner(), &config.Config{HTTPHosts: []string{""}})
	if _, _, err := h.httpProbe(context.Background(), nil, HTTPProbeInput{URL: "file:///etc/passwd"}); err == nil {
		t.Fatal("expected file:// to be refused")
	}
}
