package postfx_test

import (
	"testing"

	"github.com/nsgo-dev/game/pkg/postfx"
	"github.com/nsgo-dev/nsgo/core"
)

func TestOverPreservesChildrenUntilCoreKageBridge(t *testing.T) {
	child := core.Canvas{TestID: "world"}
	n := postfx.Over{Chain: postfx.MustCompile(postfx.VignetteEffect()), Children: []core.Node{child}, MaxSampleOffset: 4}
	got, ok := n.Render(nil).(core.ShaderEffect)
	if !ok || len(got.Children) != 1 {
		t.Fatalf("Over render = %#v, want one ShaderEffect child", n.Render(nil))
	}
	if got.Children[0].Render(nil) == nil {
		t.Fatal("Over dropped child node")
	}
}

func TestOverScreenRendersAWholeSurfaceEffect(t *testing.T) {
	n := postfx.OverScreen{Chain: postfx.MustCompile(postfx.FlashEffect())}
	if _, ok := n.Render(nil).(core.ScreenEffect); !ok {
		t.Fatalf("OverScreen render = %#v, want core.ScreenEffect", n.Render(nil))
	}
}
