package text

import "github.com/nsgo-dev/nsgo/core"

// TextEffects describes style effects shared by bitmap, platform and rich text paths.
// Rendering backends may support a subset of effects while preserving this value.
type TextEffects struct {
	Outline      float32
	OutlineColor core.Color
	Shadow       core.Point
	ShadowColor  core.Color
	ShadowBlur   float32
	Underline    bool
	Strike       bool
}
