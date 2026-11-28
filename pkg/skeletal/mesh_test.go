package skeletal

import "testing"

func TestDeformMesh(t *testing.T) {
	m := MeshAttachment{Vertices: []float32{0, 0, 1, 0}, UVs: []float32{0, 0, 1, 0}, Triangles: []uint16{0, 1, 1}, Weights: [][]MeshWeight{{{Bone: "root", Weight: 1}}, {{Bone: "root", Weight: 1}}}}
	if err := m.Validate(map[string]bool{"root": true}); err != nil {
		t.Fatal(err)
	}
	v := DeformMesh(m, map[string]BoneTransform{"root": {X: 2, ScaleX: 1, ScaleY: 1}}, nil)
	if v[0] != 2 {
		t.Fatal(v)
	}
}
