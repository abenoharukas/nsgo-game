package scenemodel

import (
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"math"
	"testing"
)

func TestLightFade(t *testing.T) {
	cases := []struct {
		name            string
		f               sceneformat.FadeSettings
		d, wantL, wantS float32
	}{
		{"off", sceneformat.FadeSettings{}, 10, 1, 1},
		{"before", sceneformat.FadeSettings{Begin: 8, Length: 4}, 4, 1, 1},
		{"mid", sceneformat.FadeSettings{Begin: 8, Length: 4}, 10, .5, .25},
		{"after", sceneformat.FadeSettings{Begin: 8, Length: 4}, 13, 0, 0},
		{"hard", sceneformat.FadeSettings{Begin: 8}, 8, 0, 0},
		{"shadow", sceneformat.FadeSettings{Begin: 8, Length: 4, Shadow: 12}, 10, .5, .5},
	}
	for _, tc := range cases {
		l, s := LightFade(tc.f, tc.d)
		if math.Abs(float64(l-tc.wantL)) > 1e-5 || math.Abs(float64(s-tc.wantS)) > 1e-5 {
			t.Errorf("%s got %v,%v want %v,%v", tc.name, l, s, tc.wantL, tc.wantS)
		}
		if s > l+1e-6 {
			t.Errorf("shadow > light")
		}
	}
}
