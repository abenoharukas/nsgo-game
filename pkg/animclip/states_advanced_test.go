package animclip_test

import (
	"github.com/nsgo-dev/game/pkg/animclip"
	"testing"
)

func TestAdvancedStateFieldsRoundTrip(t *testing.T) {
	d, err := animclip.ParseStateMachine([]byte("version: 1\nentry: walk\nstates:\n  - {name: idle, clip: idle.animation.yaml}\n  - {name: walk, clip: walk.animation.yaml, blend2d: {x: face.x, y: face.y, mode: discrete, samples: [{x: 0, y: 1, clip: walk_down}]}}\ntransitions:\n  - {from: walk, to: idle, onEnd: true, switch: sync, xfade: 0.1, priority: 1}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d.States[1].Blend2D == nil || d.Transitions[0].Switch != "sync" {
		t.Fatal("advanced fields missing")
	}
}
