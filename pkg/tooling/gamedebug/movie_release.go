//go:build release

package gamedebug

import (
	"context"
	"errors"

	"github.com/nsgo-dev/game"
)

// MovieOptions configures deterministic frame capture in development builds.
type MovieOptions struct {
	Dir     string
	FPS     int
	Frames  int
	Capture func() ([]byte, error)
}

// MovieResult describes a completed frame-sequence capture.
type MovieResult struct {
	Frames       int
	Steps        int
	MetadataPath string
}

// RecordMovie reports that movie capture is unavailable in release builds.
func RecordMovie(context.Context, *game.Loop, MovieOptions) (MovieResult, error) {
	return MovieResult{}, errors.New("gamedebug: movie capture is unavailable in release builds")
}
