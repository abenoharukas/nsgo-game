package social

import "testing"

func TestFriendInviteAcceptBlock(t *testing.T) {
	g := NewGraph()
	if err := g.AddFriend("a", "b"); err != nil {
		t.Fatal(err)
	}
	if len(g.Friends("b", StateInviteReceived)) != 1 {
		t.Fatal()
	}
	if err := g.AddFriend("b", "a"); err != nil {
		t.Fatal(err)
	}
	if len(g.Friends("a", StateFriend)) != 1 {
		t.Fatal()
	}
	g.Block("a", "b")
	if !g.Blocked("b", "a") {
		t.Fatal()
	}
	if err := g.AddFriend("a", "b"); err != ErrBlocked {
		t.Fatal(err)
	}
}

func TestFriendLimitsAndRemoval(t *testing.T) {
	g := NewGraph()
	g.MaxPendingInvites = 1
	if err := g.AddFriend("a", "b"); err != nil {
		t.Fatal(err)
	}
	if err := g.AddFriend("a", "c"); err != ErrLimit {
		t.Fatalf("second invite=%v", err)
	}
	if !g.RemoveFriend("a", "b") || len(g.Friends("a", "")) != 0 {
		t.Fatal("remove did not clear edge")
	}
	if err := g.AddFriend("a", "c"); err != nil {
		t.Fatal(err)
	}
	g.Block("", "a")
	if g.Blocked("", "a") {
		t.Fatal("invalid block mutated graph")
	}
}
