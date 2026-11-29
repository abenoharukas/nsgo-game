package postfx

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// DistortKind selects how a screen-reading region offsets pixels behind it.
type DistortKind uint8

const (
	DistortRing DistortKind = iota
	DistortNoise
	DistortNormal
	DistortMirror
)

// DistortRegion describes one view-space region. Regions are evaluated in
// insertion order and copied by Distortion.Set for deterministic frame setup.
type DistortRegion struct {
	Kind     DistortKind
	Center   core.Point
	Radius   float32
	Width    float32
	Strength float32
	Texture  core.ImageSource
	Flip     bool
}

// Distortion stores screen-reading regions for a frame. It is intentionally a
// data source that can be consumed by a renderer or shader pass without touching
// simulation state.
type Distortion struct {
	max     int
	regions []DistortRegion
}

// NewDistortion creates a bounded region collection. A non-positive max uses 1.
func NewDistortion(max int) *Distortion {
	if max <= 0 {
		max = 1
	}
	return &Distortion{max: max}
}

// Set replaces the regions, truncating deterministically at the configured cap.
func (d *Distortion) Set(regions []DistortRegion) {
	if d == nil {
		return
	}
	d.regions = slices.Clone(regions)
	if len(d.regions) > d.max {
		d.regions = d.regions[:d.max]
	}
}

// Regions returns a copy of the current frame's regions.
func (d *Distortion) Regions() []DistortRegion {
	if d == nil {
		return nil
	}
	return slices.Clone(d.regions)
}
