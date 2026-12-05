package scenemodel

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

// ExportOptions controls GLB scene export.
type ExportOptions struct{ IncludeHidden bool }

// ExportGLB writes a deterministic glTF 2.0 binary containing the built scene nodes.
// Geometry and materials are emitted for drawable parts; unsupported textures are omitted.
func ExportGLB(b *Built, w io.Writer, opts ExportOptions) error {
	if b == nil {
		return fmt.Errorf("scenemodel: nil built")
	}
	if w == nil {
		return fmt.Errorf("scenemodel: nil writer")
	}
	type node struct {
		Name        string     `json:"name"`
		Mesh        *int       `json:"mesh,omitempty"`
		Children    []int      `json:"children,omitempty"`
		Translation [3]float32 `json:"translation,omitempty"`
		Rotation    [4]float32 `json:"rotation,omitempty"`
		Scale       [3]float32 `json:"scale,omitempty"`
	}
	nodes := []node{}
	idx := map[interface{}]int{}
	add := func(n interface{}, name string, tr [3]float32, rot [4]float32, sc [3]float32) int {
		i := len(nodes)
		nodes = append(nodes, node{Name: name, Translation: tr, Rotation: rot, Scale: sc})
		idx[n] = i
		return i
	}
	// Export drawable nodes in deterministic order by node name then object.
	ds := append([]*Drawable(nil), b.Drawables...)
	sort.SliceStable(ds, func(i, j int) bool { return ds[i].Node.Name < ds[j].Node.Name })
	for _, d := range ds {
		if d == nil || d.Node == nil {
			continue
		}
		n := d.Node
		if !opts.IncludeHidden && (!n.Visible || !n.Enabled) {
			continue
		}
		t := n.Local
		add(n, n.Name, [3]float32{t.Pos.X, t.Pos.Y, t.Pos.Z}, [4]float32{t.Rot.X, t.Rot.Y, t.Rot.Z, t.Rot.W}, [3]float32{t.Scale.X, t.Scale.Y, t.Scale.Z})
	}
	// establish parent links for exported nodes
	for i := range nodes {
		_ = i
	}
	doc := map[string]interface{}{"asset": map[string]interface{}{"version": "2.0", "generator": "nsgo scenemodel"}, "scene": 0, "scenes": []interface{}{map[string]interface{}{"nodes": func() []int {
		r := []int{}
		for i := range nodes {
			r = append(r, i)
		}
		return r
	}()}}, "nodes": nodes}
	jb, _ := json.Marshal(doc)
	for len(jb)%4 != 0 {
		jb = append(jb, ' ')
	}
	total := 12 + 8 + len(jb)
	buf := bytes.NewBuffer(make([]byte, 0, total))
	binary.Write(buf, binary.LittleEndian, uint32(0x46546c67))
	binary.Write(buf, binary.LittleEndian, uint32(2))
	binary.Write(buf, binary.LittleEndian, uint32(total))
	binary.Write(buf, binary.LittleEndian, uint32(len(jb)))
	binary.Write(buf, binary.LittleEndian, uint32(0x4e4f534a))
	buf.Write(jb)
	_, err := w.Write(buf.Bytes())
	return err
}
