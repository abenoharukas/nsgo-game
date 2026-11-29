package main

import (
	"os"
	"path/filepath"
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
