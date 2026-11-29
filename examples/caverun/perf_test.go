package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestReleaseSessionRecordsFrameSummary(t *testing.T) {
	var game *caveRun
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return rootWithHook(cx, func(g *caveRun) { game = g })
	}, caveRunTestMediaOptions())
	app.Advance(time.Second)
	if got := game.Session.Summary(); got.Version != 1 || got.Frames == 0 {
		t.Fatalf("session summary=%+v", got)
	}
}
