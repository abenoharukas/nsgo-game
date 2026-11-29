//go:build !js

package netplay_test

import (
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/online/netplay"
)

// A client connected before StopAccepting keeps its session and exchanges packets afterwards, while a new client is refused because the listener is closed.
func TestServeWebSocketStopAcceptingKeepsSessions(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv, err := netplay.ServeWebSocket(ln, 0, netplay.Auth{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Close() }()
	if srv.Addr().String() != ln.Addr().String() {
		t.Fatalf("Addr = %s, want %s", srv.Addr(), ln.Addr())
	}
	if srv.LocalID() != 1 {
		t.Fatalf("LocalID = %d, want the default server ID 1", srv.LocalID())
	}

	url := "ws://" + srv.Addr().String() + "/game"
	cli, err := netplay.DialWebSocket(url, nil)
	if err != nil {
		t.Fatalf("DialWebSocket: %v", err)
	}
	defer func() { _ = cli.Close() }()
	waitPeers(t, srv, 1, 2*time.Second)

	if err := srv.StopAccepting(); err != nil {
		t.Fatalf("StopAccepting: %v", err)
	}
	if err := srv.StopAccepting(); err != nil {
		t.Fatalf("second StopAccepting: %v", err)
	}
	if late, err := netplay.DialWebSocket(url, nil); err == nil {
		_ = late.Close()
		t.Fatal("DialWebSocket succeeded after StopAccepting")
	}

	want := []byte("still-here")
	if err := cli.Send(1, netplay.ChannelReliableOrdered, want); err != nil {
		t.Fatalf("cli.Send: %v", err)
	}
	if pkt := waitPacket(t, srv, 2*time.Second); pkt.From != cli.LocalID() || !bytes.Equal(pkt.Payload, want) {
		t.Fatalf("client->server after StopAccepting: from=%d payload=%q", pkt.From, pkt.Payload)
	}
	if err := srv.Send(cli.LocalID(), netplay.ChannelReliableOrdered, want); err != nil {
		t.Fatalf("srv.Send: %v", err)
	}
	if pkt := waitPacket(t, cli, 2*time.Second); !bytes.Equal(pkt.Payload, want) {
		t.Fatalf("server->client after StopAccepting: payload=%q", pkt.Payload)
	}

	if err := srv.Close(); err != nil {
		t.Fatalf("Close after StopAccepting: %v", err)
	}
}

func TestServeWebSocketRejectsNilListener(t *testing.T) {
	if _, err := netplay.ServeWebSocket(nil, 1, netplay.Auth{}); err == nil {
		t.Fatal("nil listener accepted")
	}
}
