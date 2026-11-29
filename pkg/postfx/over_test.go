package postfx

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestOverPreservesChildren(t *testing.T) {
	child := core.Text{Content: "HUD"}
	n := Over{Chain: MustCompile(VignetteEffect()), Children: []core.Node{child}}
	if got := n.Render(nil); got == nil {
		t.Fatal("Over.Render returned nil with children")
	}
}
