package tools

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// BackupCheckInput is the input for the backup_check tool.
type BackupCheckInput struct {
	Path        string `json:"path" jsonschema:"allowlisted backup directory to inspect"`
	MaxAgeHours int    `json:"max_age_hours" jsonschema:"maximum acceptable age of the newest file, in hours"`
}

// BackupCheckOutput is the result of a backup_check call.
type BackupCheckOutput struct {
	Path       string  `json:"path"`
	NewestFile string  `json:"newest_file"`
	AgeHours   float64 `json:"age_hours"`
	SizeBytes  int64   `json:"size_bytes"`
	Status     string  `json:"status"` // "OK" or "STALE"
}

func (h *Handlers) backupCheck(_ context.Context, _ *mcp.CallToolRequest, in BackupCheckInput) (*mcp.CallToolResult, BackupCheckOutput, error) {
	if !h.cfg.AllowsBackupPath(in.Path) {
		return nil, BackupCheckOutput{}, fmt.Errorf("backup path %q is not in the allowlist", in.Path)
	}

	entries, err := os.ReadDir(in.Path)
	if err != nil {
		return nil, BackupCheckOutput{}, fmt.Errorf("reading backup directory: %w", err)
	}

	var newestName string
	var newestInfo os.FileInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if newestInfo == nil || info.ModTime().After(newestInfo.ModTime()) {
			newestInfo = info
			newestName = e.Name()
		}
	}
	if newestInfo == nil {
		return nil, BackupCheckOutput{}, fmt.Errorf("no files found in %s", in.Path)
	}

	age := time.Since(newestInfo.ModTime())
	ageHours := age.Hours()
	status := "OK"
	if in.MaxAgeHours > 0 && ageHours > float64(in.MaxAgeHours) {
		status = "STALE"
	}

	return nil, BackupCheckOutput{
		Path:       in.Path,
		NewestFile: newestName,
		AgeHours:   ageHours,
		SizeBytes:  newestInfo.Size(),
		Status:     status,
	}, nil
}
