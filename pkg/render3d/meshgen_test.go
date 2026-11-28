package render3d_test

import (
	"github.com/nsgo-dev/game/pkg/math3d"
	"github.com/nsgo-dev/game/pkg/render3d"
	"testing"
)

func TestMeshGenerateNormalsAndTangents(t *testing.T) {
	m := render3d.Mesh{Positions: []math3d.Vec3{{X: 0, Y: 0, Z: 0}, {X: 1, Y: 0, Z: 0}, {X: 0, Y: 1, Z: 0}}, UVs: []math3d.Vec2{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}}
	if err := m.GenerateNormals(true, 0); err != nil {
		t.Fatal(err)
	}
	if m.Normals[0].Z < .99 {
		t.Fatal(m.Normals)
	}
	if err := m.GenerateTangents(); err != nil {
		t.Fatal(err)
	}
	if len(m.Tangents) != 3 {
		t.Fatal("tangents missing")
	}
}
