package editor

import (
	"path/filepath"
	"testing"
)

func TestProjectAssetPathStaysInsideProject(t *testing.T) {
	project := filepath.Join(t.TempDir(), "game.yaml")
	if _, err := projectAssetPath(project, "../outside.skel.yaml"); err == nil {
		t.Fatal("path traversal was accepted")
	}
	path, err := projectAssetPath(project, "assets/new.skel.yaml")
	if err != nil || filepath.Base(path) != "new.skel.yaml" {
		t.Fatalf("path = %q, err = %v", path, err)
	}
}
