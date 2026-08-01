package main

import (
	"strings"
	"testing"
)

func TestParseMax(t *testing.T) {
	cases := []struct {
		in   string
		want float64
		ok   bool
	}{
		{"85", 85, true},
		{"72.5%", 72.5, true},
		{" 90 ", 90, true},
		{"0", 0, false},
		{"101", 0, false},
		{"abc", 0, false},
	}
	for _, c := range cases {
		got, err := ParseMax(c.in)
		if c.ok && err != nil {
			t.Fatalf("ParseMax(%q) returned error: %v", c.in, err)
		}
		if !c.ok && err == nil {
			t.Fatalf("ParseMax(%q) accepted an out-of-range value", c.in)
		}
		if c.ok && got != c.want {
			t.Fatalf("ParseMax(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestEvaluateBoundary(t *testing.T) {
	below := Evaluate("/var", 84.9, 85)
	if !below.OK {
		t.Fatal("usage below the limit should pass")
	}
	atLimit := Evaluate("/var", 85, 85)
	if atLimit.OK {
		t.Fatal("usage at the limit should fail")
	}
}

func TestFormatResult(t *testing.T) {
	line := FormatResult(Result{Path: "/var", UsedPct: 62.4, MaxPct: 85, OK: true})
	if !strings.HasPrefix(line, "ok") {
		t.Fatalf("expected ok prefix, got %q", line)
	}
	if !strings.Contains(line, "/var") || !strings.Contains(line, "62.4%") {
		t.Fatalf("report line missing details: %q", line)
	}
}

func TestExitCode(t *testing.T) {
	passing := []Result{{Path: "/var", OK: true}, {Path: "/tmp", OK: true}}
	if code := ExitCode(passing); code != 0 {
		t.Fatalf("ExitCode(passing) = %d, want 0", code)
	}
	mixed := []Result{{Path: "/var", OK: true}, {Path: "/tmp", OK: false}}
	if code := ExitCode(mixed); code != 1 {
		t.Fatalf("ExitCode(mixed) = %d, want 1", code)
	}
}

func TestScanPaths(t *testing.T) {
	input := "# comment\n\n/var\n  /tmp  \n/data\n"
	paths, err := ScanPaths(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ScanPaths returned error: %v", err)
	}
	want := []string{"/var", "/tmp", "/data"}
	if len(paths) != len(want) {
		t.Fatalf("ScanPaths returned %d paths, want %d", len(paths), len(want))
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("path %d = %q, want %q", i, paths[i], want[i])
		}
	}
}
