package cutscene

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"testing"
)

func TestEasingResourceModes(t *testing.T) {
	for _, mode := range resource.Interps() {
		if !mode.Eases() {
			continue
		}
		got := Easing(mode).At(.25)
		want := mode.Eval(.25)
		if got != want {
			t.Errorf("%s: got %v want %v", mode, got, want)
		}
	}
	if Easing("step").At(.5) != 0 {
		t.Fatal("step should hold")
	}
}
