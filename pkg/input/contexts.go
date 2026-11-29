package input

import (
	"cmp"
	"maps"
	"math"
	"slices"

	"github.com/nsgo-dev/game/pkg/math2d"
)

// InputContext is a named set of action bindings for one mode of play, such as walking, driving or a menu, pushed onto an Actions with PushContext.
//
// While a context is enabled its bindings are evaluated together with the bindings made with Bind. A physical Input bound in a context consumes that Input for every context of lower precedence and for the bindings made with Bind, so they do not see it: a menu context that binds Enter to "confirm" stops a gameplay binding of Enter to "interact" from firing until the menu is popped or disabled.
type InputContext struct {
	// Name identifies the context; pushing a context with the name of one already pushed replaces it.
	Name string
	// Priority orders contexts: a higher priority takes precedence, and among equal priorities the context pushed last does.
	Priority int
	// Bindings maps action names to the physical inputs that drive them while the context is enabled.
	Bindings map[string][]Input
}

type pushedContext struct {
	name     string
	priority int
	seq      uint64
	enabled  bool
	bindings map[string][]Input
}

// PushContext adds c to a, enabled, replacing any context already pushed under c.Name. A context with an empty name is ignored. a keeps its own copy of c.Bindings.
func (a *Actions) PushContext(c InputContext) {
	if a == nil || c.Name == "" {
		return
	}
	bindings := make(map[string][]Input, len(c.Bindings))
	for name, inputs := range c.Bindings {
		if name == "" || len(inputs) == 0 {
			continue
		}
		list := make([]Input, len(inputs))
		for i, in := range inputs {
			list[i] = normalizeInput(in)
		}
		bindings[name] = list
	}
	before := a.liveBindings()
	a.ctxSeq++
	pc := pushedContext{name: c.Name, priority: c.Priority, seq: a.ctxSeq, enabled: true, bindings: bindings}
	a.contexts = slices.DeleteFunc(a.contexts, func(p pushedContext) bool { return p.name == c.Name })
	a.contexts = append(a.contexts, pc)
	// Highest priority first; among equal priorities the latest push first.
	slices.SortStableFunc(a.contexts, func(x, y pushedContext) int {
		if x.priority != y.priority {
			return cmp.Compare(y.priority, x.priority)
		}
		return cmp.Compare(y.seq, x.seq)
	})
	a.contextsChanged(before)
}

// PopContext removes the context pushed under name and reports whether there was one.
func (a *Actions) PopContext(name string) bool {
	if a == nil {
		return false
	}
	i := slices.IndexFunc(a.contexts, func(p pushedContext) bool { return p.name == name })
	if i < 0 {
		return false
	}
	before := a.liveBindings()
	a.contexts = slices.Delete(a.contexts, i, i+1)
	a.contextsChanged(before)
	return true
}

// SetContextEnabled enables or disables the context pushed under name, keeping its place among the other contexts, and reports whether there was one. A disabled context's bindings are neither evaluated nor consume input.
func (a *Actions) SetContextEnabled(name string, enabled bool) bool {
	if a == nil {
		return false
	}
	i := slices.IndexFunc(a.contexts, func(p pushedContext) bool { return p.name == name })
	if i < 0 {
		return false
	}
	if a.contexts[i].enabled != enabled {
		before := a.liveBindings()
		a.contexts[i].enabled = enabled
		a.contextsChanged(before)
	}
	return true
}

// Contexts returns the names of the enabled contexts, highest precedence first.
func (a *Actions) Contexts() []string {
	if a == nil {
		return nil
	}
	var out []string
	for _, c := range a.contexts {
		if c.enabled {
			out = append(out, c.name)
		}
	}
	return out
}

// liveBindings returns the bindings a evaluates: those made with Bind while no context is pushed, and otherwise the merge of the enabled contexts and those made with Bind after consumption.
func (a *Actions) liveBindings() map[string][]Input {
	if len(a.contexts) == 0 {
		return a.bindings
	}
	return a.live
}

// rebuildLive recomputes a.live from the enabled contexts, in precedence order, and then the bindings made with Bind, dropping every Input that a layer of higher precedence binds.
func (a *Actions) rebuildLive() {
	if len(a.contexts) == 0 {
		a.live = nil
		return
	}
	live := make(map[string][]Input)
	var claimed []Input
	layer := func(b map[string][]Input) {
		var added []Input
		for _, name := range slices.Sorted(maps.Keys(b)) {
			for _, in := range b[name] {
				if slices.Contains(claimed, in) || slices.Contains(live[name], in) {
					continue
				}
				live[name] = append(live[name], in)
				added = append(added, in)
			}
		}
		// Bindings in the same layer share an Input, as Bind does, so claims apply only to the layers below.
		claimed = append(claimed, added...)
	}
	for _, c := range a.contexts {
		if c.enabled {
			layer(c.bindings)
		}
	}
	layer(a.bindings)
	a.live = live
}

// contextsChanged rebuilds the live bindings after a context change, given the live bindings from before it, and resamples every action without latching a press, as Bind does, forgetting the state of actions that are no longer bound.
func (a *Actions) contextsChanged(before map[string][]Input) {
	a.rebuildLive()
	now := a.liveBindings()
	for name := range before {
		if _, ok := now[name]; !ok {
			delete(a.rawActive, name)
			delete(a.latched, name)
		}
	}
	if len(now) > 0 && a.rawActive == nil {
		a.rawActive = make(map[string]bool, len(now))
	}
	for name := range now {
		a.rawActive[name] = a.activeNow(name)
	}
	a.wake()
}

// VectorBinding reads a two-dimensional action from two axes, such as axes bound with BindAxis over four movement actions or with BindGamepadAxis over one stick.
type VectorBinding struct {
	// X and Y name the axes, read with Axis, for the vector's components.
	X, Y string
	// Raw, when true, returns the two axis values as read. By default a vector longer than 1, such as two digital axes held at once, is scaled back to length 1, so a diagonal is no faster than a straight line; a shorter vector, such as a partly tilted stick, is returned as read.
	Raw bool
}

// BindVector binds vector name to b, replacing any previous binding for name. Calling BindVector with empty X and Y unbinds name.
func (a *Actions) BindVector(name string, b VectorBinding) {
	if a == nil || name == "" {
		return
	}
	if b.X == "" && b.Y == "" {
		delete(a.vectors, name)
		return
	}
	if a.vectors == nil {
		a.vectors = make(map[string]VectorBinding)
	}
	a.vectors[name] = b
}

// VectorBinding returns the binding of vector name.
func (a *Actions) VectorBinding(name string) (VectorBinding, bool) {
	if a == nil {
		return VectorBinding{}, false
	}
	b, ok := a.vectors[name]
	return b, ok
}

// Vector returns the value of vector name for the current step, as VectorBinding describes, or the zero vector if name is unbound.
func (a *Actions) Vector(name string) math2d.Vec2 {
	if a == nil {
		return math2d.Vec2{}
	}
	b, ok := a.vectors[name]
	if !ok {
		return math2d.Vec2{}
	}
	var x, y float64
	if b.X != "" {
		x = a.Axis(b.X)
	}
	if b.Y != "" {
		y = a.Axis(b.Y)
	}
	if !b.Raw {
		if l := math.Hypot(x, y); l > 1 {
			x /= l
			y /= l
		}
	}
	return math2d.Vec2{X: float32(x), Y: float32(y)}
}
