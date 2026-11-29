package editor

import (
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/game/pkg/math3d"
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

func TestProjectAssetCreationRejectsTraversalBeforeOpeningAsset(t *testing.T) {
	project := filepath.Join(t.TempDir(), "game.yaml")

	rig := &Editor{History: NewHistory(), ProjectPath: project}
	if err := rig.NewRigProjectFile("../outside.skel.yaml", "outside", ""); err == nil {
		t.Fatal("rig traversal was accepted")
	}
	if rig.RigOpen() {
		t.Fatal("rig traversal opened an asset")
	}

	grid := &Editor{History: NewHistory(), ProjectPath: project}
	if err := grid.NewGridMapProjectFile("../outside.gridmap.yaml", "", math3d.Vec3{X: 1, Y: 1, Z: 1}); err == nil {
		t.Fatal("grid map traversal was accepted")
	}
	if grid.GridMap() != nil {
		t.Fatal("grid map traversal opened an asset")
	}
}
