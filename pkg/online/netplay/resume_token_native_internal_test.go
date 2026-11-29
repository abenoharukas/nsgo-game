//go:build !js

package netplay

import (
	"errors"
	"testing"
	"time"
)

// A new client object, as after an app restart, resumes the session from a stored token within the grace period, a token the server already replaced is only a fresh join, and past the grace period the stored token is a fresh join too.
func TestWebSocketResumeTokenResumesFromANewClient(t *testing.T) {
	clock := newFakeClock()
	srv, err := ListenWebSocket("127.0.0.1:0", 2, tokenAuth(clock, 5*time.Second, nil))
	if err != nil {
		t.Fatalf("ListenWebSocket: %v", err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	url := "ws://" + srv.Addr().String() + "/game"

	first, err := DialWebSocket(url, []byte("good"))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = first.Close() })
	id := first.LocalID()
	_ = nextEvent(t, srv, srv.changed)
	stored := first.ResumeToken()
	if stored == "" {
		t.Fatal("ResumeToken is empty after the welcome")
	}

	cutWS(first)
	if ev := nextEvent(t, srv, srv.changed); ev != (PeerEvent{Kind: PeerDropped, Peer: id}) {
		t.Fatalf("event = %+v, want dropped", ev)
	}
	clock.Advance(4 * time.Second)

	second, err := DialWebSocketResume(url, []byte("good"), stored)
	if err != nil {
		t.Fatalf("resume dial: %v", err)
	}
	t.Cleanup(func() { _ = second.Close() })
	if second.LocalID() != id || !second.Resumed() {
		t.Fatalf("resume dial ID=%d resumed=%v, want %d resumed", second.LocalID(), second.Resumed(), id)
	}
	if ev := nextEvent(t, srv, srv.changed); ev != (PeerEvent{Kind: PeerResumed, Peer: id}) {
		t.Fatalf("event = %+v, want resumed", ev)
	}
	fresh := second.ResumeToken()
	if fresh == stored {
		t.Fatal("the resume handshake did not replace the token")
	}

	// The stored token's secret was replaced by that handshake, so presenting it again cannot take the session over.
	stale, err := DialWebSocketResume(url, []byte("good"), stored)
	if err != nil {
		t.Fatalf("stale dial: %v", err)
	}
	if stale.LocalID() == id || stale.Resumed() {
		t.Fatalf("stale token got ID=%d resumed=%v, want a new peer", stale.LocalID(), stale.Resumed())
	}
	if ev := nextEvent(t, srv, srv.changed); ev != (PeerEvent{Kind: PeerJoined, Peer: stale.LocalID()}) {
		t.Fatalf("event = %+v, want a new join", ev)
	}
	if err := stale.Close(); err != nil {
		t.Fatalf("close stale: %v", err)
	}
	_ = nextEvent(t, srv, srv.changed)
	if second.State() != ConnOpen {
		t.Fatalf("resumed client state = %v after the stale dial", second.State())
	}

	// Past the grace period the current token is a fresh join.
	cutWS(second)
	if ev := nextEvent(t, srv, srv.changed); ev != (PeerEvent{Kind: PeerDropped, Peer: id}) {
		t.Fatalf("event = %+v, want dropped", ev)
	}
	clock.Advance(5 * time.Second)
	if ev := nextEvent(t, srv, srv.changed); ev != (PeerEvent{Kind: PeerLeft, Peer: id}) {
		t.Fatalf("event = %+v, want left after the grace period", ev)
	}
	late, err := DialWebSocketResume(url, []byte("good"), fresh)
	if err != nil {
		t.Fatalf("late dial: %v", err)
	}
	t.Cleanup(func() { _ = late.Close() })
	if late.LocalID() == id || late.Resumed() {
		t.Fatalf("late token got ID=%d resumed=%v, want a new peer", late.LocalID(), late.Resumed())
	}
}

func TestDialWebSocketResumeRefusesAMalformedToken(t *testing.T) {
	if _, err := DialWebSocketResume("ws://127.0.0.1:1/game", []byte("good"), "not a token"); !errors.Is(err, ErrInvalidResumeToken) {
		t.Fatalf("err = %v, want ErrInvalidResumeToken", err)
	}
}
