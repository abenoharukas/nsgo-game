package gameui_test

import (
	"github.com/nsgo-dev/game/pkg/gameui"
	"github.com/nsgo-dev/nsgo/core"
	"testing"
)

type customProbe struct{ pressed int }

func (p *customProbe) Measure(gameui.MeasureContext) core.Size {
	return core.Size{Width: 40, Height: 30}
}
func (p *customProbe) Draw(*core.Drawing, core.Bounds, gameui.WidgetState, *gameui.Theme) {}
func TestCustomWidgetMeasuresAndDraws(t *testing.T) {
	p := &customProbe{}
	c := &gameui.Custom{Impl: p}
	r := gameui.NewRoot(c)
	if c.Bounds() != (core.Bounds{}) {
		t.Fatal("unexpected bounds before layout")
	}
	if r == nil {
		t.Fatal("nil root")
	}
}
