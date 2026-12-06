package render3d

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// SpatialMeshChunk holds a spatially bucketed sub-mesh and its tight local-space AABB.
type SpatialMeshChunk struct {
	Mesh     Mesh
	LocalMin math3d.Vec3
	LocalMax math3d.Vec3
}

// SplitMeshSpatialXZ splits a large world-spanning [Mesh] into XZ grid cells of cellSize world units
// so each chunk receives a tight AABB for view-frustum and shadow-cascade culling.
// Meshes with fewer than minTriangles triangles or smaller horizontal extent than 1.25*cellSize
// are returned intact as a single chunk.
func SplitMeshSpatialXZ(mesh Mesh, lmin, lmax math3d.Vec3, cellSize float32, minTriangles int) []SpatialMeshChunk {
	if cellSize <= 0 {
		return []SpatialMeshChunk{{Mesh: mesh, LocalMin: lmin, LocalMax: lmax}}
	}
	if minTriangles <= 0 {
		minTriangles = 2000
	}
	pos := mesh.Positions
	idx := mesh.Indices
	var triCount int
	if len(idx) > 0 {
		triCount = len(idx) / 3
	} else {
		triCount = len(pos) / 3
	}
	spanX := lmax.X - lmin.X
	spanZ := lmax.Z - lmin.Z
	if triCount < minTriangles || (spanX <= cellSize*1.25 && spanZ <= cellSize*1.25) {
		return []SpatialMeshChunk{{Mesh: mesh, LocalMin: lmin, LocalMax: lmax}}
	}

	type cellKey struct{ gx, gz int32 }
	invCell := 1.0 / float64(cellSize)
	buckets := make(map[cellKey][]uint32, 64)

	for t := range triCount {
		var i0, i1, i2 uint32
		if len(idx) > 0 {
			i0, i1, i2 = idx[t*3], idx[t*3+1], idx[t*3+2]
		} else {
			i0, i1, i2 = uint32(t*3), uint32(t*3+1), uint32(t*3+2)
		}
		if int(i0) >= len(pos) || int(i1) >= len(pos) || int(i2) >= len(pos) {
			continue
		}
		p0, p1, p2 := pos[i0], pos[i1], pos[i2]
		cx := float64(p0.X+p1.X+p2.X) * (1.0 / 3.0)
		cz := float64(p0.Z+p1.Z+p2.Z) * (1.0 / 3.0)
		key := cellKey{
			gx: int32(math.Floor(cx * invCell)),
			gz: int32(math.Floor(cz * invCell)),
		}
		buckets[key] = append(buckets[key], i0, i1, i2)
	}
	if len(buckets) <= 1 {
		return []SpatialMeshChunk{{Mesh: mesh, LocalMin: lmin, LocalMax: lmax}}
	}

	hasNorm := len(mesh.Normals) == len(pos)
	hasUV := len(mesh.UVs) == len(pos)
	remapStamp := make([]uint32, len(pos))
	remapIdx := make([]uint32, len(pos))
	var curStamp uint32

	chunks := make([]SpatialMeshChunk, 0, len(buckets))
	for _, triIdx := range buckets {
		if len(triIdx) == 0 {
			continue
		}
		curStamp++
		cPos := make([]math3d.Vec3, 0, min(len(triIdx), len(pos)))
		var cNorm []math3d.Vec3
		if hasNorm {
			cNorm = make([]math3d.Vec3, 0, cap(cPos))
		}
		var cUV []math3d.Vec2
		if hasUV {
			cUV = make([]math3d.Vec2, 0, cap(cPos))
		}
		cIdx := make([]uint32, len(triIdx))
		cmin := math3d.Vec3{X: math.MaxFloat32, Y: math.MaxFloat32, Z: math.MaxFloat32}
		cmax := math3d.Vec3{X: -math.MaxFloat32, Y: -math.MaxFloat32, Z: -math.MaxFloat32}

		for j, vi := range triIdx {
			if remapStamp[vi] != curStamp {
				remapStamp[vi] = curStamp
				newIdx := uint32(len(cPos))
				remapIdx[vi] = newIdx
				p := pos[vi]
				cPos = append(cPos, p)
				if hasNorm {
					cNorm = append(cNorm, mesh.Normals[vi])
				}
				if hasUV {
					cUV = append(cUV, mesh.UVs[vi])
				}
				if p.X < cmin.X {
					cmin.X = p.X
				}
				if p.Y < cmin.Y {
					cmin.Y = p.Y
				}
				if p.Z < cmin.Z {
					cmin.Z = p.Z
				}
				if p.X > cmax.X {
					cmax.X = p.X
				}
				if p.Y > cmax.Y {
					cmax.Y = p.Y
				}
				if p.Z > cmax.Z {
					cmax.Z = p.Z
				}
			}
			cIdx[j] = remapIdx[vi]
		}
		chunks = append(chunks, SpatialMeshChunk{
			Mesh: Mesh{
				Positions: cPos,
				Normals:   cNorm,
				UVs:       cUV,
				Indices:   cIdx,
			},
			LocalMin: cmin,
			LocalMax: cmax,
		})
	}
	return chunks
}

// StaticShadowSource describes a static mesh instance to bake into a [StaticShadowGrid].
type StaticShadowSource struct {
	Mesh  Mesh
	World math3d.Mat4
}

type staticShadowCell struct {
	mesh     *GPUMesh
	triCount int
	worldMin math3d.Vec3
	worldMax math3d.Vec3
}

// StaticShadowGrid holds static shadow-casting geometry pre-merged into world-space XZ cells.
// Each cell is drawn with an identity transform (zero per-frame uniform writes) and tight AABB culling,
// turning thousands of static shadow draw calls into a handful of depth-only draws per cascade.
type StaticShadowGrid struct {
	cells []staticShadowCell
}

// BuildStaticShadowGrid bakes static shadow casters into world-space cells of size cellSize.
func BuildStaticShadowGrid(cx *core.Scope, dev *gpu.Device, sources []StaticShadowSource, cellSize float32, retained bool) (*StaticShadowGrid, error) {
	if dev == nil {
		return nil, gpu.Error{Code: gpu.ErrDeviceLost, Message: "render3d: nil device"}
	}
	if cellSize <= 0 {
		cellSize = 64.0
	}
	type cellKey struct{ gx, gz int32 }
	type cellAccum struct {
		positions []math3d.Vec3
		indices   []uint32
		wmin      math3d.Vec3
		wmax      math3d.Vec3
	}
	invCell := 1.0 / float64(cellSize)
	accum := make(map[cellKey]*cellAccum, 128)

	for _, src := range sources {
		pos := src.Mesh.Positions
		idx := src.Mesh.Indices
		if len(pos) == 0 {
			continue
		}
		var triCount int
		if len(idx) > 0 {
			triCount = len(idx) / 3
		} else {
			triCount = len(pos) / 3
		}
		for t := range triCount {
			var i0, i1, i2 uint32
			if len(idx) > 0 {
				i0, i1, i2 = idx[t*3], idx[t*3+1], idx[t*3+2]
			} else {
				i0, i1, i2 = uint32(t*3), uint32(t*3+1), uint32(t*3+2)
			}
			if int(i0) >= len(pos) || int(i1) >= len(pos) || int(i2) >= len(pos) {
				continue
			}
			wp0 := src.World.TransformPoint(pos[i0])
			wp1 := src.World.TransformPoint(pos[i1])
			wp2 := src.World.TransformPoint(pos[i2])
			cxp := float64(wp0.X+wp1.X+wp2.X) * (1.0 / 3.0)
			czp := float64(wp0.Z+wp1.Z+wp2.Z) * (1.0 / 3.0)
			key := cellKey{
				gx: int32(math.Floor(cxp * invCell)),
				gz: int32(math.Floor(czp * invCell)),
			}
			acc := accum[key]
			if acc == nil {
				acc = &cellAccum{
					wmin: math3d.Vec3{X: math.MaxFloat32, Y: math.MaxFloat32, Z: math.MaxFloat32},
					wmax: math3d.Vec3{X: -math.MaxFloat32, Y: -math.MaxFloat32, Z: -math.MaxFloat32},
				}
				accum[key] = acc
			}
			base := uint32(len(acc.positions))
			acc.positions = append(acc.positions, wp0, wp1, wp2)
			acc.indices = append(acc.indices, base, base+1, base+2)
			for _, wp := range [3]math3d.Vec3{wp0, wp1, wp2} {
				if wp.X < acc.wmin.X {
					acc.wmin.X = wp.X
				}
				if wp.Y < acc.wmin.Y {
					acc.wmin.Y = wp.Y
				}
				if wp.Z < acc.wmin.Z {
					acc.wmin.Z = wp.Z
				}
				if wp.X > acc.wmax.X {
					acc.wmax.X = wp.X
				}
				if wp.Y > acc.wmax.Y {
					acc.wmax.Y = wp.Y
				}
				if wp.Z > acc.wmax.Z {
					acc.wmax.Z = wp.Z
				}
			}
		}
	}

	grid := &StaticShadowGrid{cells: make([]staticShadowCell, 0, len(accum))}
	for key, acc := range accum {
		if len(acc.indices) == 0 {
			continue
		}
		gm, err := UploadMesh(cx, dev, Mesh{
			Positions: acc.positions,
			Indices:   acc.indices,
		}, MeshUpload{
			Label:    fmt.Sprintf("render3d.shadow_cell_%d_%d", key.gx, key.gz),
			Retained: retained,
		})
		if err != nil {
			continue
		}
		grid.cells = append(grid.cells, staticShadowCell{
			mesh:     gm,
			triCount: len(acc.indices) / 3,
			worldMin: acc.wmin,
			worldMax: acc.wmax,
		})
	}
	return grid, nil
}

// CellCount returns the number of merged GPU shadow cells in g.
func (g *StaticShadowGrid) CellCount() int {
	if g == nil {
		return 0
	}
	return len(g.cells)
}

// DrawCascade culls g's cells against lightViewProj and submits visible cells to csm inside pass.
// Returns the number of draw calls and triangles submitted.
func (g *StaticShadowGrid) DrawCascade(csm *CascadedShadowMap, pass *gpu.RenderPass, lightViewProj math3d.Mat4) (draws, tris int) {
	if g == nil || csm == nil || pass == nil || len(g.cells) == 0 {
		return 0, 0
	}
	frustum := math3d.FrustumFromMat4(lightViewProj)
	ident := math3d.Mat4Identity()
	for i := range g.cells {
		c := &g.cells[i]
		if !shadowAABBInFrustum(frustum, c.worldMin, c.worldMax) {
			continue
		}
		if csm.DrawCaster(pass, c.mesh, ident) {
			draws++
			tris += c.triCount
		}
	}
	return draws, tris
}

// VisibleByScreenRatio reports whether a bounding sphere at center with radius projects large enough
// from eye to be drawn (or is closer than minDist).
func VisibleByScreenRatio(center math3d.Vec3, radius float32, eye math3d.Vec3, minRatio, minDist float32) bool {
	if minRatio <= 0 {
		return true
	}
	maxDist := radius / minRatio
	if maxDist < minDist {
		maxDist = minDist
	}
	return center.Sub(eye).LenSq() <= maxDist*maxDist
}

func shadowAABBInFrustum(f math3d.Frustum, bmin, bmax math3d.Vec3) bool {
	for _, p := range f.Planes {
		px := bmin.X
		if p.Normal.X >= 0 {
			px = bmax.X
		}
		py := bmin.Y
		if p.Normal.Y >= 0 {
			py = bmax.Y
		}
		pz := bmin.Z
		if p.Normal.Z >= 0 {
			pz = bmax.Z
		}
		if p.Normal.X*px+p.Normal.Y*py+p.Normal.Z*pz+p.D < 0 {
			return false
		}
	}
	return true
}
