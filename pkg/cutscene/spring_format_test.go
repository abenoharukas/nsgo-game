package cutscene_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/game/pkg/cutscene"
)

func TestSpringTrackRoundTrips(t *testing.T) {
	const source = `version: 2
kind: timeline
length: 4s
tracks:
  - id: tail
    kind: spring
    root: tail0
    tip: tail3
    spring:
      stiffness: 1.5
      drag: 0.4
      gravity: [0, -1, 0]
      radius: 0.05
      wind: [0.3, 0, 0]
      colliders:
        - object: body
          radius: 0.55
          offset: [0, 0, 0]
    clips:
      - id: sway
        start: 0s
        duration: 4s
        easeIn: 200ms
        easeOut: 200ms
`
	c, err := cutscene.Parse([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Tracks) != 1 || c.Tracks[0].Kind != cutscene.TrackSpring || c.Tracks[0].Root != "tail0" || c.Tracks[0].Tip != "tail3" {
		t.Fatalf("spring track did not parse: %+v", c.Tracks)
	}
	if c.Tracks[0].Spring == nil || c.Tracks[0].Spring.Stiffness != 1.5 || len(c.Tracks[0].Spring.Colliders) != 1 {
		t.Fatalf("spring settings did not parse: %+v", c.Tracks[0].Spring)
	}
	encoded, err := cutscene.Encode(c)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := cutscene.Parse(encoded)
	if err != nil {
		t.Fatal(err)
	}
	encoded2, err := cutscene.Encode(c2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, encoded2) {
		t.Fatalf("spring encoding is not stable:\n%s\n---\n%s", encoded, encoded2)
	}
}

func TestSpringTrackRejectsInvalidSettings(t *testing.T) {
	base := "version: 2\nkind: timeline\nlength: 1s\ntracks:\n  - kind: spring\n    root: a\n    tip: b\n    spring:\n      %s\n    clips:\n      - {start: 0s, duration: 1s}\n"
	for _, tc := range []struct {
		name, field string
		setting     string
	}{
		{"negative stiffness", "tracks[0].spring.stiffness", "stiffness: -1"},
		{"large drag", "tracks[0].spring.drag", "drag: 2"},
		{"negative radius", "tracks[0].spring.radius", "radius: -1"},
		{"missing collider object", "tracks[0].spring.colliders[0].object", "colliders:\n        - radius: 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := cutscene.Parse([]byte(fmt.Sprintf(base, tc.setting)))
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("Parse error = %v, want field %s", err, tc.field)
			}
		})
	}
}
