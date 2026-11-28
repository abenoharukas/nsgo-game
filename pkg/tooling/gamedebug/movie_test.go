//go:build !release

package gamedebug

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/game"
)

func TestRecordMovieDeterministicFrames(t *testing.T) {
	dir := t.TempDir()
	loop := &game.Loop{Rate: 60}
	state := 0
	loop.Update = func(_ time.Duration) { state++ }
	_, err := RecordMovie(context.Background(), loop, MovieOptions{Dir: dir, FPS: 30, Frames: 2, Capture: func() ([]byte, error) {
		return []byte{byte(state), 0x89, 0x50}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := state, 4; got != want {
		t.Fatalf("updates = %d, want %d", got, want)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "movie.yaml")); err != nil || string(got) != "version: 1\nfps: 30\nframes: 2\nsteps: 4\nstepDuration: 16.666666ms\n" {
		t.Fatalf("metadata = %q, err %v", got, err)
	}
}
