package sceneformat

import "testing"

func TestDiffScenes(t *testing.T) {
	a := &SceneDoc{Layers: []LayerDoc{{Name: "w", Objects: []ObjectDoc{{ID: "a"}}}}}
	b := &SceneDoc{Layers: []LayerDoc{{Name: "w", Objects: []ObjectDoc{{ID: "a", X: 2}, {ID: "b"}}}}}
	d := DiffScenes(a, b)
	if len(d.Added) != 1 || len(d.Changed) != 1 {
		t.Fatal(d)
	}
}
