//go:build !release

package sprite

// DrawCounter counts the draw submissions of the sprite batches, tilemap layers, scenes and particle emitters it is attached to as their Stats, and why items left or broke an atlas run. Draw only adds to it; call Reset once per frame for per-frame figures. A nil counter costs nothing, and release builds compile the counting methods to no-ops.
type DrawCounter struct {
	// AtlasCalls counts Drawing.DrawAtlas submissions, and AtlasSprites the items in them.
	AtlasCalls, AtlasSprites int
	// SingleCalls counts items drawn on their own.
	SingleCalls int
	// LayerCalls counts whole-layer submissions drawn in one operation, such as a cached tilemap layer, a chunk or an image layer.
	LayerCalls int
	// Reasons counts why items drew on their own or a run was cut short, by reason: "tint", "blend", "mask", "effect", "mirror" and "unevenScale" for a sprite that cannot draw through DrawAtlas, "lone" for a run of one, "alphaChange" for a run cut where opacity changes between full and faded, and "imageChange" for a tilemap run cut where the tileset image changes.
	Reasons map[string]int
}

// Reset zeroes every count, keeping the Reasons map for reuse.
func (c *DrawCounter) Reset() {
	if c == nil {
		return
	}
	c.AtlasCalls = 0
	c.SingleCalls = 0
	c.AtlasSprites = 0
	c.LayerCalls = 0
	clear(c.Reasons)
}

// Atlas records one Drawing.DrawAtlas submission of n items.
func (c *DrawCounter) Atlas(n int) {
	if c == nil {
		return
	}
	c.AtlasCalls++
	c.AtlasSprites += n
}

// Single records one item drawn on its own for reason, which is also counted in Reasons.
func (c *DrawCounter) Single(reason string) {
	if c == nil {
		return
	}
	c.SingleCalls++
	c.BreakReason(reason)
}

// BreakReason records that a run was cut short for reason without drawing an item on its own.
func (c *DrawCounter) BreakReason(reason string) {
	if c == nil {
		return
	}
	if c.Reasons == nil {
		c.Reasons = map[string]int{}
	}
	c.Reasons[reason]++
}

// Layer records one whole-layer submission drawn in one operation.
func (c *DrawCounter) Layer() {
	if c == nil {
		return
	}
	c.LayerCalls++
}

// Totals returns the draw calls, items and batches the counts describe: a draw call per atlas run, single or whole-layer submission; an item per item in an atlas run and per single; and a batch per atlas run and whole-layer submission.
func (c *DrawCounter) Totals() (drawCalls, items, batches int) {
	if c == nil {
		return 0, 0, 0
	}
	return c.AtlasCalls + c.SingleCalls + c.LayerCalls, c.AtlasSprites + c.SingleCalls, c.AtlasCalls + c.LayerCalls
}
