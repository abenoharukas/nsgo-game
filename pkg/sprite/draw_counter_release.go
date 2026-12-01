//go:build release

package sprite

// DrawCounter is a zero-cost stub in release builds: the counting methods do nothing, and the fields stay at zero.
type DrawCounter struct {
	// AtlasCalls counts Drawing.DrawAtlas submissions, and AtlasSprites the items in them.
	AtlasCalls, AtlasSprites int
	// SingleCalls counts items drawn on their own.
	SingleCalls int
	// LayerCalls counts whole-layer submissions drawn in one operation.
	LayerCalls int
	// Reasons counts why items drew on their own or a run was cut short.
	Reasons map[string]int
}

// Reset zeroes the counts in release builds, where nothing adds to them.
func (c *DrawCounter) Reset() {
	if c == nil {
		return
	}
	c.AtlasCalls, c.AtlasSprites, c.SingleCalls, c.LayerCalls = 0, 0, 0, 0
	clear(c.Reasons)
}

// Atlas does nothing in release builds.
func (*DrawCounter) Atlas(int) {}

// Single does nothing in release builds.
func (*DrawCounter) Single(string) {}

// BreakReason does nothing in release builds.
func (*DrawCounter) BreakReason(string) {}

// Layer does nothing in release builds.
func (*DrawCounter) Layer() {}

// Totals always returns zeroes in release builds.
func (*DrawCounter) Totals() (drawCalls, items, batches int) { return 0, 0, 0 }
