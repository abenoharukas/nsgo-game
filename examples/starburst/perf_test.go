package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestReleaseSessionRecordsFrameSummary(t *testing.T) {
	var gc *GameController
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		var node core.Node
		gc, node = NewGameView(cx, DefaultSeed)
		return node
	})
	app.Advance(time.Second)
	if got := gc.Session.Summary(); got.Version != 1 || got.Frames == 0 {
		t.Fatalf("session summary=%+v", got)
	}
}
