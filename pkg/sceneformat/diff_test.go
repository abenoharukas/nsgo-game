package sceneformat

import "testing"

func TestDiffObjectsReportsAddedRemovedAndChanged(t *testing.T) {
	a := &SceneDoc{Version: 1, Layers: []LayerDoc{{Name: "world", Objects: []ObjectDoc{{ID: "door", X: 1}, {ID: "old"}}}}}
	b := &SceneDoc{Version: 1, Layers: []LayerDoc{{Name: "world", Objects: []ObjectDoc{{ID: "door", X: 2}, {ID: "new"}}}}}
	changes := DiffObjects(a, b)
	if len(changes) != 3 {
		t.Fatalf("changes = %+v, want 3", changes)
	}
	if changes[0].ID != "door" || changes[1].ID != "old" || changes[2].ID != "new" {
		t.Fatalf("change order = %+v, want door old new", changes)
	}
}

func TestDiffObjectsPreservesDocumentTraversalOrder(t *testing.T) {
	a := &SceneDoc{Layers: []LayerDoc{{Objects: []ObjectDoc{{ID: "z"}, {ID: "a"}}}}}
	b := &SceneDoc{Layers: []LayerDoc{{Objects: []ObjectDoc{{ID: "a", X: 1}, {ID: "m"}, {ID: "z", X: 2}}}}}
	changes := DiffObjects(a, b)
	if len(changes) != 3 {
		t.Fatalf("changes = %+v, want 3", changes)
	}
	if changes[0].ID != "z" || changes[0].Kind != ObjectChanged {
		t.Fatalf("first change = %+v, want z changed", changes[0])
	}
	if changes[1].ID != "a" || changes[1].Kind != ObjectChanged {
		t.Fatalf("second change = %+v, want a changed", changes[1])
	}
	if changes[2].ID != "m" || changes[2].Kind != ObjectAdded {
		t.Fatalf("third change = %+v, want m added", changes[2])
	}
}
