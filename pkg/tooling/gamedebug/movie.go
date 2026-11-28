//go:build !release

package gamedebug

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/nsgo-dev/game"
)

// MovieOptions configures deterministic frame-sequence capture from a paused
// game loop. Capture returns one complete PNG image per output frame.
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

// RecordMovie advances loop by a fixed number of simulation steps per output
// frame and writes deterministic frame-000001.png files plus movie.yaml.
func RecordMovie(ctx context.Context, loop *game.Loop, opts MovieOptions) (MovieResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if loop == nil {
		return MovieResult{}, errors.New("gamedebug: nil loop")
	}
	if opts.Dir == "" {
		return MovieResult{}, errors.New("gamedebug: movie output directory is empty")
	}
	if opts.FPS <= 0 || opts.Frames <= 0 {
		return MovieResult{}, errors.New("gamedebug: movie FPS and Frames must be positive")
	}
	if opts.Capture == nil {
		return MovieResult{}, errors.New("gamedebug: nil movie capture callback")
	}
	rate := loop.StepRate()
	if rate%opts.FPS != 0 {
		return MovieResult{}, fmt.Errorf("gamedebug: loop rate %d is not divisible by movie FPS %d", rate, opts.FPS)
	}
	stepsPerFrame := rate / opts.FPS
	if err := os.MkdirAll(opts.Dir, 0o755); err != nil {
		return MovieResult{}, err
	}
	result := MovieResult{MetadataPath: filepath.Join(opts.Dir, "movie.yaml")}
	for frame := 1; frame <= opts.Frames; frame++ {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}
		run := loop.StepNow(stepsPerFrame)
		result.Steps += run
		data, err := opts.Capture()
		if err != nil {
			return result, fmt.Errorf("gamedebug: capture frame %d: %w", frame, err)
		}
		if len(data) == 0 {
			return result, fmt.Errorf("gamedebug: capture frame %d returned empty image", frame)
		}
		name := filepath.Join(opts.Dir, fmt.Sprintf("frame-%06d.png", frame))
		if err := os.WriteFile(name, data, 0o644); err != nil {
			return result, err
		}
		result.Frames++
	}
	metadata := fmt.Sprintf("version: 1\nfps: %d\nframes: %d\nsteps: %d\nstepDuration: %s\n", opts.FPS, result.Frames, result.Steps, (time.Second / time.Duration(rate)).String())
	if err := os.WriteFile(result.MetadataPath, []byte(metadata), 0o644); err != nil {
		return result, err
	}
	return result, nil
}
