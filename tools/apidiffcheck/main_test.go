package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadStability(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "stability.md")
	if err := os.WriteFile(file, []byte("| `game` | Stable |\n| `game/pkg/input` | Stable |\n| `game/pkg/editor` | Experimental |\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readStability(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].path != "game" || got[1].status != "experimental" {
		t.Fatalf("readStability = %+v", got)
	}
}

func TestRejectsSelfComparison(t *testing.T) {
	dir := t.TempDir()
	if err := validateDirs(dir, dir); err == nil {
		t.Fatal("validateDirs accepted the same checkout for base and head")
	}
	other := filepath.Join(dir, "head")
	if err := validateDirs(dir, other); err != nil {
		t.Fatalf("validateDirs rejected distinct checkouts: %v", err)
	}
}

func TestReadMoves(t *testing.T) {
	file := filepath.Join(t.TempDir(), "api-moves.yaml")
	if err := os.WriteFile(file, []byte("moves:\n  - from: game/pkg/old\n    to: game/pkg/new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	moves, err := readMoves(file)
	if err != nil {
		t.Fatal(err)
	}
	if moves["game/pkg/old"] != "game/pkg/new" {
		t.Fatalf("moves = %#v", moves)
	}
}

func TestCompareReportsPackageRemovedFromBaseStability(t *testing.T) {
	base := t.TempDir()
	head := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, "go.mod"), []byte("module github.com/nsgo-dev/game\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(head, "go.mod"), []byte("module github.com/nsgo-dev/game\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(base, "pkg", "old"), 0o755); err != nil {
		t.Fatal(err)
	}
	report, breaking, err := compare(
		[]packageStatus{{path: "game/pkg/old", status: "experimental"}},
		[]packageStatus{},
		nil,
		base,
		head,
		"unused",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !breaking || !strings.Contains(report, "game/pkg/old") {
		t.Fatalf("report = %q, breaking = %v", report, breaking)
	}
}
