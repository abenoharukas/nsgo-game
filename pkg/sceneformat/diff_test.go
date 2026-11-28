package sceneformat

import "testing"

func TestDiffScenes(t *testing.T) {
	a := &SceneDoc{Layers: []LayerDoc{{Objects: []ObjectDoc{{ID: "a", X: 1}}}}}
	b := &SceneDoc{Layers: []LayerDoc{{Objects: []ObjectDoc{{ID: "a", X: 2}, {ID: "b"}}}}}
	d := DiffScenes(a, b)
	if len(d.Changed) != 1 || len(d.Added) != 1 {
		t.Fatalf("%+v", d)
	}
}
