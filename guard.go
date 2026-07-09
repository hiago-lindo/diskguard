package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Result records one mount check: the measured usage, the configured limit,
// and whether the mount stayed below that limit.
type Result struct {
	Path    string
	UsedPct float64
	MaxPct  float64
	OK      bool
}

// ParseMax accepts a bare number or a number with a trailing percent sign and
// rejects values outside the open interval (0, 100].
func ParseMax(raw string) (float64, error) {
	trimmed := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "%"))
	value, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid threshold %q", raw)
	}
	if value <= 0 || value > 100 {
		return 0, fmt.Errorf("threshold %.1f outside 1..100", value)
	}
	return value, nil
}

// Evaluate compares a measured usage percentage against the limit. A mount at
// exactly the limit counts as over the limit so alerts fire before writes fail.
func Evaluate(path string, usedPct, maxPct float64) Result {
	return Result{
		Path:    path,
		UsedPct: usedPct,
		MaxPct:  maxPct,
		OK:      usedPct < maxPct,
	}
}

// FormatResult renders a single fixed-width report line.
func FormatResult(r Result) string {
	state := "ok"
	if !r.OK {
		state = "over"
	}
	return fmt.Sprintf("%-5s %-24s %5.1f%% (limit %.1f%%)", state, r.Path, r.UsedPct, r.MaxPct)
}

// ExitCode returns 1 when any result is over the limit and 0 otherwise.
func ExitCode(results []Result) int {
	for _, r := range results {
		if !r.OK {
			return 1
		}
	}
	return 0
}

// ScanPaths reads mount paths line by line, skipping blank lines and comments.
// The scanner buffer is raised so long paths or trailing annotations still fit.
func ScanPaths(reader io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	paths := make([]string, 0, 8)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		paths = append(paths, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return paths, nil
}
