package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadAndAllowlists(t *testing.T) {
	path := writeTempConfig(t, `
units:
  - nginx
  - docker
backup_paths:
  - /var/backups/app
http_hosts:
  - localhost:8080
`)
	c, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if !c.AllowsUnit("nginx") {
		t.Error("expected nginx to be allowed")
	}
	if c.AllowsUnit("ssh") {
		t.Error("expected ssh to be refused")
	}
	if !c.AllowsBackupPath("/var/backups/app") {
		t.Error("expected backup path to be allowed")
	}
	if c.AllowsBackupPath("/etc/passwd") {
		t.Error("expected arbitrary path to be refused")
	}
	if !c.AllowsHost("localhost:8080") {
		t.Error("expected host to be allowed")
	}
	if c.AllowsHost("evil.example.com") {
		t.Error("expected unknown host to be refused")
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load("/nonexistent/config.yaml"); err == nil {
		t.Error("expected error for missing file")
	}
}
