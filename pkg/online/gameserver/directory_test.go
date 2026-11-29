package gameserver

import (
	"crypto/ed25519"
	"testing"
	"time"
)

func TestSignedReservationRejectsForgedAndExpiredClaims(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	res := Reservation{Room: 2, Account: "a", Expires: time.Now().Add(time.Minute)}
	signed, err := SignReservation(res, priv)
	if err != nil {
		t.Fatal(err)
	}
	if err := signed.Verify(pub, time.Now()); err != nil {
		t.Fatal(err)
	}
	signed.Reservation.Account = "other"
	if err := signed.Verify(pub, time.Now()); err == nil {
		t.Fatal("forged reservation accepted")
	}
	signed.Reservation = res
	if err := signed.Verify(pub, time.Now().Add(2*time.Minute)); err == nil {
		t.Fatal("expired reservation accepted")
	}
}

func TestMemoryDirectoryExpiresAndPlacesDeterministically(t *testing.T) {
	now := time.Now()
	d := &MemoryDirectory{TTL: time.Second}
	if err := d.Register(ServerInfo{Address: "b", Region: "us", Capacity: 4, Rooms: 1, SeenAt: now.Add(-2 * time.Second)}); err != nil {
		t.Fatal(err)
	}
	if err := d.Register(ServerInfo{Address: "a", Region: "us", Capacity: 4, Rooms: 0, SeenAt: now}); err != nil {
		t.Fatal(err)
	}
	got, err := d.Place("us")
	if err != nil || got.Address != "a" {
		t.Fatalf("place=%+v err=%v", got, err)
	}
	if err := d.Heartbeat("a", now); err != nil {
		t.Fatal(err)
	}
	if got := d.List("us"); len(got) != 1 || got[0].Address != "a" {
		t.Fatalf("live servers=%+v", got)
	}
}
