package postfx

import "github.com/nsgo-dev/nsgo/core"

// Over describes a post-processing boundary around child nodes. The chain and
// its uniforms are retained as a stable contract while targets without a
// child-to-image shader path render children directly.
type Over struct {
	Chain        *Chain
	Uniforms     []core.Uniforms
	UniformsFunc func() []core.Uniforms
	Children     []core.Node
	Style        core.Style
	StyleFunc    func() core.Style
	OnPress      func(core.PressEvent)
	OnLayout     func(core.Bounds)
	Ref          *core.Ref
	Label        string
	TestID       string
}

// Render preserves child layout and input routing on platforms where the
// engine cannot capture a subtree into a shader image.
func (o Over) Render(cx *core.Scope) core.Node {
	return core.Group(o.Children).Render(cx)
}

// OverScreen describes a whole-surface post-processing boundary. Its chain is
// available to render backends that support screen effects.
type OverScreen struct {
	Chain        *Chain
	Uniforms     []core.Uniforms
	UniformsFunc func() []core.Uniforms
	Progress     float64
	ProgressFunc func() float64
}

// Render is a no-op until the active NSGo target provides a Kage-backed screen
// effect. It keeps the boundary available for target integration.
func (OverScreen) Render(*core.Scope) core.Node { return nil }
