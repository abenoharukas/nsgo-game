package gameui

// PointerFilter controls whether a widget consumes a pointer press.
type PointerFilter uint8

const (
	PointerStop PointerFilter = iota
	PointerPass
	PointerIgnore
)

// ShouldConsume reports whether a hit should stop propagation to the world.
func (f PointerFilter) ShouldConsume() bool { return f != PointerIgnore }

// PointerResult describes a widget hit and whether it should continue to its parent.
type PointerResult struct {
	Hit      bool
	Consumed bool
}

// ResolvePointerFilter applies a widget filter to a hit. Ignore does not claim
// the pointer, Pass reports the hit without consuming it, and Stop consumes it.
func ResolvePointerFilter(filter PointerFilter, hit bool) PointerResult {
	if !hit || filter == PointerIgnore {
		return PointerResult{}
	}
	return PointerResult{Hit: true, Consumed: filter == PointerStop}
}
