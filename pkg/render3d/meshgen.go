package render3d

import (
	"fmt"
	"github.com/nsgo-dev/game/pkg/math3d"
	"math"
)

// GenerateNormals replaces m.Normals with normals computed from triangle winding (counter-clockwise front faces).
//
// With smooth set, each vertex gets the area-weighted average of the faces that share it. When angle is positive, faces whose normals differ by more than angle degrees are split at a shared vertex before averaging. Without smooth, each vertex gets the normal of the last triangle that uses it, so flat shading needs vertices that are not shared between faces (a non-indexed mesh, or one indexed without sharing). A degenerate triangle contributes a zero normal.
func (m *Mesh) GenerateNormals(smooth bool, angle float32) error {
	if m == nil {
		return fmt.Errorf("%w: nil mesh", ErrInvalidMesh)
	}
	if err := m.Validate(); err != nil {
		return err
	}
	if !smooth || angle <= 0 || len(m.Indices) == 0 {
		m.Normals = make([]math3d.Vec3, len(m.Positions))
		m.eachTriangle(func(a, b, c uint32) {
			n := m.Positions[b].Sub(m.Positions[a]).Cross(m.Positions[c].Sub(m.Positions[a]))
			if smooth {
				m.Normals[a] = m.Normals[a].Add(n)
				m.Normals[b] = m.Normals[b].Add(n)
				m.Normals[c] = m.Normals[c].Add(n)
			} else {
				n = n.Norm()
				m.Normals[a], m.Normals[b], m.Normals[c] = n, n, n
			}
		})
		if smooth {
			for i := range m.Normals {
				m.Normals[i] = m.Normals[i].Norm()
			}
		}
		return nil
	}
	if angle >= 180 {
		angle = 180
	}
	faceCount := len(m.Indices) / 3
	faceNormal := make([]math3d.Vec3, faceCount)
	faceUnit := make([]math3d.Vec3, faceCount)
	vertexFaces := make([][]int, len(m.Positions))
	for face := 0; face < faceCount; face++ {
		a, b, c := m.Indices[face*3], m.Indices[face*3+1], m.Indices[face*3+2]
		n := m.Positions[b].Sub(m.Positions[a]).Cross(m.Positions[c].Sub(m.Positions[a]))
		faceNormal[face], faceUnit[face] = n, n.Norm()
		vertexFaces[a] = append(vertexFaces[a], face)
		vertexFaces[b] = append(vertexFaces[b], face)
		vertexFaces[c] = append(vertexFaces[c], face)
	}
	cosLimit := float32(math.Cos(float64(angle) * math.Pi / 180))
	m.Normals = make([]math3d.Vec3, len(m.Positions))
	for vertex, faces := range vertexFaces {
		if len(faces) == 0 {
			continue
		}
		groups := make([][]int, 0, len(faces))
		assigned := make(map[int]int, len(faces))
		for _, face := range faces {
			group := -1
			for i, members := range groups {
				if faceUnit[face].Dot(faceUnit[members[0]]) >= cosLimit {
					group = i
					break
				}
			}
			if group < 0 {
				groups = append(groups, []int{face})
				group = len(groups) - 1
			} else {
				groups[group] = append(groups[group], face)
			}
			assigned[face] = group
		}
		for group, members := range groups {
			n := math3d.Vec3{}
			for _, face := range members {
				n = n.Add(faceNormal[face])
			}
			n = n.Norm()
			if group == 0 {
				m.Normals[vertex] = n
				continue
			}
			newVertex := uint32(len(m.Positions))
			m.Positions = append(m.Positions, m.Positions[vertex])
			if len(m.UVs) != 0 {
				m.UVs = append(m.UVs, m.UVs[vertex])
			}
			if len(m.Colors) != 0 {
				m.Colors = append(m.Colors, m.Colors[vertex])
			}
			if len(m.Tangents) != 0 {
				m.Tangents = append(m.Tangents, m.Tangents[vertex])
			}
			if len(m.UV2s) != 0 {
				m.UV2s = append(m.UV2s, m.UV2s[vertex])
			}
			m.Normals = append(m.Normals, n)
			for _, face := range members {
				for corner := 0; corner < 3; corner++ {
					index := face*3 + corner
					if int(m.Indices[index]) == vertex && assigned[face] == group {
						m.Indices[index] = newVertex
					}
				}
			}
		}
	}
	return nil
}

// GenerateTangents replaces m.Tangents with a tangent frame built from positions, normals and UVs, so a tangent-space normal map can be applied.
//
// Each tangent's XYZ points along increasing U, accumulated over the triangles sharing the vertex and made orthogonal to the vertex normal; W is +1 or -1, the handedness, so the bitangent is cross(normal, tangent) * W. A vertex whose triangles have degenerate UVs gets an arbitrary tangent orthogonal to its normal with W = +1. Smooth normals are generated first when m has none. Tangents require one UV per position.
func (m *Mesh) GenerateTangents() error {
	if m == nil {
		return fmt.Errorf("%w: nil mesh", ErrInvalidMesh)
	}
	if err := m.Validate(); err != nil {
		return err
	}
	if len(m.UVs) != len(m.Positions) {
		return fmt.Errorf("%w: tangents require one UV per position", ErrInvalidMesh)
	}
	if len(m.Normals) != len(m.Positions) {
		if err := m.GenerateNormals(true, 0); err != nil {
			return err
		}
	}
	tan := make([]math3d.Vec3, len(m.Positions))
	bit := make([]math3d.Vec3, len(m.Positions))
	m.eachTriangle(func(a, b, c uint32) {
		e1, e2 := m.Positions[b].Sub(m.Positions[a]), m.Positions[c].Sub(m.Positions[a])
		du1, dv1 := m.UVs[b].X-m.UVs[a].X, m.UVs[b].Y-m.UVs[a].Y
		du2, dv2 := m.UVs[c].X-m.UVs[a].X, m.UVs[c].Y-m.UVs[a].Y
		det := du1*dv2 - du2*dv1
		if det == 0 || !finite(det) {
			return
		}
		r := 1 / det
		t := e1.Scale(dv2 * r).Sub(e2.Scale(dv1 * r))
		bt := e2.Scale(du1 * r).Sub(e1.Scale(du2 * r))
		if !finite3(t) || !finite3(bt) {
			return
		}
		for _, i := range [3]uint32{a, b, c} {
			tan[i] = tan[i].Add(t)
			bit[i] = bit[i].Add(bt)
		}
	})
	m.Tangents = make([]math3d.Vec4, len(m.Positions))
	for i, n := range m.Normals {
		t := tan[i].Sub(n.Scale(n.Dot(tan[i]))).Norm()
		w := float32(1)
		if t == (math3d.Vec3{}) {
			t = math3d.Vec3Right()
			if float32(math.Abs(float64(n.Dot(t)))) > .9 {
				t = math3d.Vec3Up()
			}
			t = t.Sub(n.Scale(n.Dot(t))).Norm()
		} else if n.Cross(t).Dot(bit[i]) < 0 {
			w = -1
		}
		m.Tangents[i] = math3d.Vec4{X: t.X, Y: t.Y, Z: t.Z, W: w}
	}
	return nil
}

// eachTriangle calls fn with the vertex indices of every triangle of a validated mesh.
func (m *Mesh) eachTriangle(fn func(a, b, c uint32)) {
	if len(m.Indices) > 0 {
		for i := 0; i+2 < len(m.Indices); i += 3 {
			fn(m.Indices[i], m.Indices[i+1], m.Indices[i+2])
		}
		return
	}
	for i := 0; i+2 < len(m.Positions); i += 3 {
		fn(uint32(i), uint32(i+1), uint32(i+2))
	}
}
