package sceneformat

import "testing"

func TestDeformValidation(t *testing.T) {
	o := ObjectDoc{ID: "x", Mesh: "box", Deform: []DeformDoc{{Kind: "twist", Axis: "y", Angle: 90, Slices: 4}}}
	if err := Validate(&SceneDoc{Version: 2, Layers: []LayerDoc{{Name: "l", Objects: []ObjectDoc{o}}}}); err != nil {
		t.Fatal(err)
	}
	o.Deform[0].Limits = &[2]float32{.8, .2}
	if err := Validate(&SceneDoc{Version: 2, Layers: []LayerDoc{{Name: "l", Objects: []ObjectDoc{o}}}}); err == nil {
		t.Fatal("invalid limits accepted")
	}
}
