package scenemodel

import (
	"testing"

	"github.com/nsgo-dev/game/pkg/gltf"
	"github.com/nsgo-dev/game/pkg/math3d"
)

func TestSkinPrimitiveAppliesJointWorldAndInverseBindMatrices(t *testing.T) {
	doc := &gltf.Document{
		Nodes: []gltf.Node{
			{WorldMatrix: math3d.Mat4Identity()},
			{WorldMatrix: math3d.Translate(math3d.Vec3{X: 2})},
		},
		Skins: []gltf.Skin{{Joints: []int{1}, InverseBindMatrices: []math3d.Mat4{math3d.Mat4Identity()}}},
	}
	g := &gltfObject{doc: doc}
	prim := &gltf.Primitive{
		Positions: []math3d.Vec3{{X: 1}},
		Normals:   []math3d.Vec3{{Z: 1}},
		Joints0:   [][4]uint16{{0}},
		Weights0:  []math3d.Vec4{{X: 1}},
	}
	positions, normals, err := g.skinPrimitive(prim, 0, -1)
	if err != nil {
		t.Fatalf("skinPrimitive: %v", err)
	}
	if want := (math3d.Vec3{X: 3}); !positions[0].ApproxEqual(want, 1e-6) {
		t.Fatalf("position = %v, want %v", positions[0], want)
	}
	if want := (math3d.Vec3{Z: 1}); !normals[0].ApproxEqual(want, 1e-6) {
		t.Fatalf("normal = %v, want %v", normals[0], want)
	}
}
