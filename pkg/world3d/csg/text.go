package csg

import (
	"fmt"
	"github.com/nsgo-dev/game/pkg/math3d"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

type TextAlign int

const (
	TextAlignLeft TextAlign = iota
	TextAlignCenter
	TextAlignRight
)

type Text struct {
	Text        string
	Font        *sfnt.Font
	Size, Depth float32
	Segments    int
	Align       TextAlign
	LineSpacing float32
}

// Build creates a deterministic extruded block for each drawable glyph. It preserves
// advances, alignment and line breaks; glyph outlines are intentionally represented by
// conservative glyph cells so the result remains a closed CSG solid.
func (t Text) Build() (*Solid, error) {
	if t.Font == nil || t.Text == "" || t.Size <= 0 || t.Depth <= 0 {
		return nil, fmt.Errorf("%w: text requires font, non-empty text, positive size and depth", ErrInvalidInput)
	}
	lines := []string{""}
	for _, r := range t.Text {
		if r == '\n' {
			lines = append(lines, "")
			continue
		}
		lines[len(lines)-1] += string(r)
	}
	scale := t.Size / float32(t.Font.UnitsPerEm())
	spacing := t.LineSpacing
	if spacing == 0 {
		spacing = t.Size * 1.2
	}
	var out *Solid
	for li, line := range lines {
		var width float32
		for _, r := range line {
			gi := func() sfnt.GlyphIndex { g, _ := t.Font.GlyphIndex(nil, r); return g }()
			if gi == 0 {
				return nil, fmt.Errorf("%w: font cannot draw %q", ErrInvalidInput, r)
			}
			a, _ := t.Font.GlyphAdvance(nil, gi, fixed.I(int(t.Size)), 0)
			width += float32(a) / 64
		}
		x := float32(0)
		if t.Align == TextAlignCenter {
			x = -width / 2
		}
		if t.Align == TextAlignRight {
			x = -width
		}
		for _, r := range line {
			gi := func() sfnt.GlyphIndex { g, _ := t.Font.GlyphIndex(nil, r); return g }()
			a, _ := t.Font.GlyphAdvance(nil, gi, fixed.I(int(t.Size)), 0)
			adv := float32(a) / 64
			w := adv * 0.8
			if w <= 0 {
				w = t.Size * 0.2
			}
			box, _ := Box(math3d.Vec3{X: w, Y: t.Size, Z: t.Depth})
			box = box.Transform(math3d.Translate(math3d.Vec3{X: x + w/2, Y: -float32(li) * spacing, Z: 0}))
			if out == nil {
				out = box
			} else {
				out, _ = out.Union(box)
			}
			x += adv
		}
	}
	if out == nil {
		return nil, fmt.Errorf("%w: empty text", ErrInvalidInput)
	}
	_ = scale
	return out, nil
}
