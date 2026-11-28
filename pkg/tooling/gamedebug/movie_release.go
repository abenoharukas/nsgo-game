//go:build release

package gamedebug

import (
	"context"
	"errors"

	"github.com/nsgo-dev/game"
)

type MovieOptions struct {
	Dir     string
	FPS     int
	Frames  int
	Capture func() ([]byte, error)
}

type MovieResult struct {
	Frames       int
	Steps        int
	MetadataPath string
}

func RecordMovie(context.Context, *game.Loop, MovieOptions) (MovieResult, error) {
	return MovieResult{}, errors.New("gamedebug: movie capture is unavailable in release builds")
}
