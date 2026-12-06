package render3d_test

import (
	"testing"

	"github.com/nsgo-dev/game/pkg/math3d"
	"github.com/nsgo-dev/game/pkg/render3d"
)

func TestSplitMeshSpatialXZ(t *testing.T) {
	// Build 4000 triangles spread across [-150, 150] in X and Z.
	const n = 4000
	pos := make([]math3d.Vec3, 0, n*3)
	idx := make([]uint32, 0, n*3)
	for i := range n {
		x := float32((i%40)-20) * 7.5
		z := float32((i/40)-50) * 3.0
		base := uint32(len(pos))
		pos = append(pos,
			math3d.Vec3{X: x, Y: 0, Z: z},
			math3d.Vec3{X: x + 1, Y: 0, Z: z},
			math3d.Vec3{X: x, Y: 1, Z: z + 1},
		)
		idx = append(idx, base, base+1, base+2)
	}
	chunks := render3d.SplitMeshSpatialXZ(
		render3d.Mesh{Positions: pos, Indices: idx},
		math3d.Vec3{X: -150, Y: 0, Z: -150},
		math3d.Vec3{X: 150, Y: 1, Z: 150},
		64.0,
		1000,
	)
	if len(chunks) <= 4 {
		t.Fatalf("expected mesh to split into multiple spatial chunks, got %d", len(chunks))
	}
	totalTris := 0
	for _, c := range chunks {
		totalTris += len(c.Mesh.Indices) / 3
		if c.LocalMax.X-c.LocalMin.X > 70 {
			t.Fatalf("chunk X span too large: %v", c.LocalMax.X-c.LocalMin.X)
		}
	}
	if totalTris != n {
		t.Fatalf("triangle count mismatch: got %d, want %d", totalTris, n)
	}
}

func TestVisibleByScreenRatio(t *testing.T) {
	eye := math3d.Vec3{X: 0, Y: 0, Z: 0}
	if !render3d.VisibleByScreenRatio(math3d.Vec3{X: 0, Y: 0, Z: 50}, 1.0, eye, 0.008, 75) {
		t.Fatalf("object within minDist should be visible")
	}
	if render3d.VisibleByScreenRatio(math3d.Vec3{X: 0, Y: 0, Z: 400}, 1.0, eye, 0.008, 75) {
		t.Fatalf("tiny distant object should be culled")
	}
}
