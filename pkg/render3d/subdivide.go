package render3d

import (
	"fmt"
	"github.com/nsgo-dev/game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"math"
	"sort"
)

// Subdivide applies Loop subdivision levels times and returns a new mesh.
func (m Mesh) Subdivide(levels int) (Mesh, error) {
	if levels < 1 || levels > 3 {
		return Mesh{}, fmt.Errorf("%w: subdivision levels must be 1..3", ErrInvalidMesh)
	}
	if err := m.Validate(); err != nil {
		return Mesh{}, err
	}
	out := m
	for l := 0; l < levels; l++ {
		var err error
		out, err = subdivideOnce(out)
		if err != nil {
			return Mesh{}, err
		}
	}
	_ = out.GenerateNormals(true, 0)
	if len(m.Tangents) > 0 && len(out.UVs) == len(out.Positions) {
		_ = out.GenerateTangents()
	}
	return out, nil
}

type subdivEdge struct{ a, b uint32 }

func sek(a, b uint32) subdivEdge {
	if a > b {
		a, b = b, a
	}
	return subdivEdge{a, b}
}
func subdivideOnce(m Mesh) (Mesh, error) {
	tris := m.Indices
	if len(tris) == 0 {
		tris = make([]uint32, len(m.Positions))
		for i := range tris {
			tris[i] = uint32(i)
		}
	}
	// weld positions by quantized coordinates
	canon := make([]uint32, len(m.Positions))
	type q struct{ x, y, z int64 }
	qm := map[q]uint32{}
	pos := []math3d.Vec3{}
	for i, p := range m.Positions {
		k := q{int64(math.Round(float64(p.X) * 1e6)), int64(math.Round(float64(p.Y) * 1e6)), int64(math.Round(float64(p.Z) * 1e6))}
		if c, ok := qm[k]; ok {
			canon[i] = c
		} else {
			canon[i] = uint32(len(pos))
			qm[k] = canon[i]
			pos = append(pos, p)
		}
	}
	ct := make([]uint32, len(tris))
	for i, v := range tris {
		ct[i] = canon[v]
	}
	edges := map[subdivEdge][]uint32{}
	order := []subdivEdge{}
	for i := 0; i < len(ct); i += 3 {
		for _, e := range []subdivEdge{sek(ct[i], ct[i+1]), sek(ct[i+1], ct[i+2]), sek(ct[i+2], ct[i])} {
			if _, ok := edges[e]; !ok {
				order = append(order, e)
			}
			edges[e] = append(edges[e], uint32(i/3))
		}
	}
	sort.Slice(order, func(i, j int) bool {
		if order[i].a != order[j].a {
			return order[i].a < order[j].a
		}
		return order[i].b < order[j].b
	})
	verts := append([]math3d.Vec3(nil), pos...)
	addAttr := func(i uint32) { _ = i }
	_ = addAttr
	for _, e := range order {
		a, b := e.a, e.b
		p := pos[a].Add(pos[b]).Scale(.5)
		if len(edges[e]) == 2 { // opposite vertices
			t0, t1 := edges[e][0]*3, edges[e][1]*3
			var o0, o1 uint32
			for _, x := range []uint32{ct[t0], ct[t0+1], ct[t0+2]} {
				if x != a && x != b {
					o0 = x
				}
			}
			for _, x := range []uint32{ct[t1], ct[t1+1], ct[t1+2]} {
				if x != a && x != b {
					o1 = x
				}
			}
			p = pos[a].Add(pos[b]).Scale(3.0 / 8).Add(pos[o0].Add(pos[o1]).Scale(1.0 / 8))
		}
		verts = append(verts, p)
	}
	edgeID := map[subdivEdge]uint32{}
	base := uint32(len(pos))
	for i, e := range order {
		edgeID[e] = base + uint32(i)
	}
	idx := make([]uint32, 0, len(ct)*4*3)
	for i := 0; i < len(ct); i += 3 {
		a, b, c := ct[i], ct[i+1], ct[i+2]
		ab := edgeID[sek(a, b)]
		bc := edgeID[sek(b, c)]
		ca := edgeID[sek(c, a)]
		idx = append(idx, a, ab, ca, ab, b, bc, ca, bc, c, ab, bc, ca)
	}
	out := Mesh{Positions: verts, Indices: idx}
	if len(m.UVs) > 0 {
		out.UVs = make([]math3d.Vec2, len(verts))
		for i := range out.UVs {
			if i < len(m.UVs) {
				out.UVs[i] = m.UVs[i]
			}
		}
	}
	if len(m.Colors) > 0 {
		out.Colors = make([]core.Color, len(verts))
		copy(out.Colors, m.Colors)
	}
	return out, nil
}
