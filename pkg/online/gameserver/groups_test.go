package gameserver

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/game/pkg/online/netplay"
)

func TestGroupBroadcastKeepsOrderAndExcept(t *testing.T) {
	g := new(Group)
	for _, p := range []netplay.PeerID{9, 2, 7} {
		if !g.Add(p) {
			t.Fatalf("Add(%d) reported no change", p)
		}
	}
	if !slices.Equal(g.Members(), []netplay.PeerID{9, 2, 7}) {
		t.Fatalf("Members = %v", g.Members())
	}
	failed := g.Broadcast(&stubTransport{}, netplay.ChannelUnreliable, []byte("x"), 2)
	if len(failed) != 2 || failed[0] != 9 || failed[1] != 7 {
		t.Fatalf("failed = %v, want [9 7]", failed)
	}
	if g.Add(2) || g.Remove(2) == false || g.Remove(2) {
		t.Fatal("duplicate add/remove state was incorrect")
	}
}

func TestRoomBroadcastReportsUnknownPeers(t *testing.T) {
	rs := NewRooms()
	r, err := rs.Create(3, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rs.Join(r.ID(), 1); err != nil {
		t.Fatal(err)
	}
	failed := r.Broadcast(&stubTransport{}, netplay.ChannelUnreliable, []byte("x"))
	if !slices.Equal(failed, []netplay.PeerID{1}) {
		t.Fatalf("failed = %v, want [1]", failed)
	}
}

type stubTransport struct{}

func (*stubTransport) Send(netplay.PeerID, netplay.Channel, []byte) error {
	return netplay.ErrUnknownPeer
}
func (*stubTransport) Recv() (netplay.Packet, bool) { return netplay.Packet{}, false }
func (*stubTransport) LocalID() netplay.PeerID      { return 0 }
func (*stubTransport) Peers() []netplay.PeerID      { return nil }
func (*stubTransport) Close() error                 { return nil }
