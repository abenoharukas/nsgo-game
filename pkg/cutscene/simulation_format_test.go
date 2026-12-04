package cutscene_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/game/pkg/cutscene"
)

func TestSimulationTrackRoundTrips(t *testing.T) {
	const source = `version: 2
kind: timeline
length: 3s
tracks:
  - id: sim
    kind: simulation
    clips:
      - id: fall
        start: 500ms
        duration: 2.5s
        hold: true
`
	c, err := cutscene.Parse([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Tracks) != 1 || c.Tracks[0].Kind != cutscene.TrackSimulation || !c.Tracks[0].Clips[0].Hold {
		t.Fatalf("simulation track did not parse: %+v", c.Tracks)
	}
	a, err := cutscene.Encode(c)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := cutscene.Parse(a)
	if err != nil {
		t.Fatal(err)
	}
	b, err := cutscene.Encode(c2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("simulation encoding is not stable:\n%s\n---\n%s", a, b)
	}
}

func TestSimulationTrackRejectsInvalidFields(t *testing.T) {
	for _, tc := range []struct{ name, source, field string }{
		{"target", "target: crate", "tracks[0].target"},
		{"too long", "clips:\n      - {start: 0s, duration: 61s}", "tracks[0].clips[0].duration"},
		{"action", "clips:\n      - {start: 0s, duration: 1s, action: move3d}", "tracks[0].clips[0]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "version: 2\nkind: timeline\nlength: 70s\ntracks:\n  - kind: simulation\n    " + tc.source + "\n"
			_, err := cutscene.Parse([]byte(fmt.Sprintf("%s", source)))
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("Parse error = %v, want field %s", err, tc.field)
			}
		})
	}
}
