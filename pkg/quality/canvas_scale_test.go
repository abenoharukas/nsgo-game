package quality_test

import (
	"github.com/nsgo-dev/game/pkg/quality"
	"testing"
)

func TestSelectorCanvasScaleFollowsPreset(t *testing.T) {
	s, err := quality.NewSelector(quality.DefaultConfig(), quality.Device{})
	if err != nil {
		t.Fatal(err)
	}
	if got := s.CanvasScale(); got != quality.DefaultPreset(s.Level()).ResolutionScale {
		t.Fatalf("scale=%v", got)
	}
}
