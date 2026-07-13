//go:build unix

package main

import (
	"fmt"
	"syscall"
)

// UsagePercent reports used space as a percentage of total capacity for path.
// Available blocks are used rather than free blocks so reserved space counts
// as used, which matches what operators see in df output.
func UsagePercent(path string) (float64, error) {
	var stats syscall.Statfs_t
	if err := syscall.Statfs(path, &stats); err != nil {
		return 0, fmt.Errorf("statfs %s: %w", path, err)
	}
	total := float64(stats.Blocks) * float64(stats.Bsize)
	if total == 0 {
		return 0, fmt.Errorf("statfs %s: zero capacity", path)
	}
	free := float64(stats.Bavail) * float64(stats.Bsize)
	used := total - free
	return used / total * 100, nil
}
