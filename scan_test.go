package main

import (
	"strings"
	"testing"
)

func TestScanPathsSkipsComments(t *testing.T) {
	input := "# leading comment\n\n# another\n/var\n/srv\n"
	paths, err := ScanPaths(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ScanPaths returned error: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("got %d paths, want 2: %v", len(paths), paths)
	}
	if paths[0] != "/var" || paths[1] != "/srv" {
		t.Fatalf("unexpected paths: %v", paths)
	}
}

func TestScanPathsEmpty(t *testing.T) {
	paths, err := ScanPaths(strings.NewReader("\n# only comments\n"))
	if err != nil {
		t.Fatalf("ScanPaths returned error: %v", err)
	}
	if len(paths) != 0 {
		t.Fatalf("expected no paths, got %v", paths)
	}
}
