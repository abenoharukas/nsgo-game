package render3d

import (
	"fmt"
	"github.com/nsgo-dev/game/pkg/math3d"
	"math"
)

// GenerateNormals fills smooth or flat vertex normals from triangle winding.
func (m *Mesh) GenerateNormals(smooth bool, _ float32) error {
	if m == nil {
		return fmt.Errorf("%w: nil mesh", ErrInvalidMesh)
	}
	if err := m.Validate(); err != nil {
		return err
	}
	m.Normals = make([]math3d.Vec3, len(m.Positions))
	add := func(a, b, c uint32) {
		p0, p1, p2 := m.Positions[a], m.Positions[b], m.Positions[c]
		n := p1.Sub(p0).Cross(p2.Sub(p0))
		if smooth {
			m.Normals[a] = m.Normals[a].Add(n)
			m.Normals[b] = m.Normals[b].Add(n)
			m.Normals[c] = m.Normals[c].Add(n)
		} else {
			m.Normals[a] = n.Norm()
			m.Normals[b] = n.Norm()
			m.Normals[c] = n.Norm()
		}
	}
	if len(m.Indices) > 0 {
		for i := 0; i < len(m.Indices); i += 3 {
			add(m.Indices[i], m.Indices[i+1], m.Indices[i+2])
		}
	} else {
		for i := 0; i < len(m.Positions); i += 3 {
			add(uint32(i), uint32(i+1), uint32(i+2))
		}
	}
	if smooth {
		for i := range m.Normals {
			m.Normals[i] = m.Normals[i].Norm()
		}
	}
	return nil
}

// GenerateTangents creates a stable orthogonal tangent frame from positions and UVs.
func (m *Mesh) GenerateTangents() error {
	if m == nil || len(m.UVs) != len(m.Positions) {
		return fmt.Errorf("%w: tangents require one UV per position", ErrInvalidMesh)
	}
	if len(m.Normals) != len(m.Positions) {
		if err := m.GenerateNormals(true, 0); err != nil {
			return err
		}
	}
	m.Tangents = make([]math3d.Vec4, len(m.Positions))
	for i, n := range m.Normals {
		t := math3d.Vec3Right()
		if float32(math.Abs(float64(n.Dot(t)))) > .9 {
			t = math3d.Vec3Up()
		}
		t = t.Sub(n.Scale(n.Dot(t))).Norm()
		m.Tangents[i] = math3d.Vec4{X: t.X, Y: t.Y, Z: t.Z, W: 1}
		_ = i
	}
	return nil
}
