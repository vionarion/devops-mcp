package tools

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const diskUsageWarnPercent = 85

// DiskUsageInput is the (empty) input for the disk_usage tool.
type DiskUsageInput struct{}

// DiskFilesystem describes one mounted filesystem's usage.
type DiskFilesystem struct {
	Filesystem string `json:"filesystem"`
	MountPoint string `json:"mount_point"`
	SizeKB     int64  `json:"size_kb"`
	UsedKB     int64  `json:"used_kb"`
	AvailKB    int64  `json:"avail_kb"`
	UsePercent int    `json:"use_percent"`
	AboveWarn  bool   `json:"above_warn_threshold"`
}

// DiskUsageOutput is the result of a disk_usage call.
type DiskUsageOutput struct {
	Filesystems []DiskFilesystem `json:"filesystems"`
}

// pseudoFilesystemTypes excludes virtual filesystems that aren't real
// storage (tmpfs, devtmpfs, overlay noise, etc.) via `df -T -l -x`.
var pseudoFilesystemTypes = []string{"tmpfs", "devtmpfs", "squashfs", "overlay"}

func (h *Handlers) diskUsage(ctx context.Context, _ *mcp.CallToolRequest, _ DiskUsageInput) (*mcp.CallToolResult, DiskUsageOutput, error) {
	args := []string{"-k", "-l", "-P"}
	for _, t := range pseudoFilesystemTypes {
		args = append(args, "-x", t)
	}

	res, err := h.run.Run(ctx, "df", args...)
	if err != nil {
		return nil, DiskUsageOutput{}, fmt.Errorf("running df: %w", err)
	}
	if res.ExitCode != 0 {
		return nil, DiskUsageOutput{}, fmt.Errorf("df exited %d: %s", res.ExitCode, redactLine(res.Stderr))
	}

	fs, err := parseDF(res.Stdout)
	if err != nil {
		return nil, DiskUsageOutput{}, err
	}
	return nil, DiskUsageOutput{Filesystems: fs}, nil
}

// parseDF parses the fixed-column output of `df -k -P`.
func parseDF(out string) ([]DiskFilesystem, error) {
	lines := splitNonEmptyLines(out)
	if len(lines) == 0 {
		return nil, nil
	}
	var result []DiskFilesystem
	for _, line := range lines[1:] { // skip header
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		size, _ := strconv.ParseInt(fields[1], 10, 64)
		used, _ := strconv.ParseInt(fields[2], 10, 64)
		avail, _ := strconv.ParseInt(fields[3], 10, 64)
		percent, _ := strconv.Atoi(strings.TrimSuffix(fields[4], "%"))

		result = append(result, DiskFilesystem{
			Filesystem: fields[0],
			SizeKB:     size,
			UsedKB:     used,
			AvailKB:    avail,
			UsePercent: percent,
			MountPoint: fields[5],
			AboveWarn:  percent >= diskUsageWarnPercent,
		})
	}
	return result, nil
}
