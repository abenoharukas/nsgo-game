package sceneformat_test

import (
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"testing"
)

func TestTerrainObjectReferenceValidates(t *testing.T) {
	doc, err := sceneformat.Parse([]byte("version: 4\nlayers:\n- name: world\n  objects:\n  - id: ground\n    terrain: worlds/island.terrain.yaml\n"))
	if err != nil || doc.Layers[0].Objects[0].Terrain == "" {
		t.Fatalf("terrain scene parse = %#v, %v", doc, err)
	}
	if _, err := sceneformat.Parse([]byte("version: 4\nlayers:\n- name: world\n  objects:\n  - id: ground\n    mesh: box\n    terrain: worlds/island.terrain.yaml\n")); err == nil {
		t.Fatal("terrain and mesh were accepted together")
	}
	if _, err := sceneformat.Parse([]byte("version: 3\nlayers:\n- name: world\n  objects:\n  - id: ground\n    terrain: worlds/island.terrain.yaml\n")); err == nil {
		t.Fatal("terrain was accepted before scene format version 4")
	}
}
