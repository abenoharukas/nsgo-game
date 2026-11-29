package sceneformat

import "testing"

func TestDiffObjectsReportsAddedRemovedAndChanged(t *testing.T) {
	a := &SceneDoc{Version: 1, Layers: []LayerDoc{{Name: "world", Objects: []ObjectDoc{{ID: "door", X: 1}, {ID: "old"}}}}}
	b := &SceneDoc{Version: 1, Layers: []LayerDoc{{Name: "world", Objects: []ObjectDoc{{ID: "door", X: 2}, {ID: "new"}}}}}
	changes := DiffObjects(a, b)
	if len(changes) != 3 {
		t.Fatalf("changes = %+v, want 3", changes)
	}
}
