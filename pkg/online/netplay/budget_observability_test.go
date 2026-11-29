package netplay_test

import (
	"github.com/nsgo-dev/game/pkg/online/netplay"
	"testing"
)

func TestPeerBudgetReportsConfiguredRate(t *testing.T) {
	w := netplay.NewServerWorld(netplay.NewLoopbackHub(netplay.LoopbackConfig{}).AddPeer(1))
	if got, hz := w.PeerBudget(); got != 0 || hz != 0 {
		t.Fatalf("default budget=%d/%d", got, hz)
	}
	w.SetPeerBudget(64*1024, 30)
	if got, hz := w.PeerBudget(); got != 64*1024 || hz != 30 {
		t.Fatalf("budget=%d/%d", got, hz)
	}
}
