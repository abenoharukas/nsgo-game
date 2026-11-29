// Command dedicatedserver runs one fixed-step match in a plain Go process. Build it with `go build ./examples/dedicatedserver`; it needs no NSGo app, window or cgo.
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/nsgo-dev/game/pkg/online/gameserver"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var ticks uint64
	results := gameserver.NewResultsBackend()
	match := &gameserver.Match{
		Name: "example",
		Rate: 60,
		Update: func(dt time.Duration) {
			ticks++
			_ = dt
		},
		OnStop: func() {
			result := gameserver.ResultCommit{
				MatchID: "example-match-1",
				Wallet:  []gameserver.WalletGrant{{Account: "player-1", Currency: "coins", Amount: 100}},
			}
			if _, err := results.Commit(context.Background(), result); err != nil {
				log.Printf("commit match result: %v", err)
				return
			}
			log.Printf("match stopped after %d ticks and granted 100 coins", ticks)
		},
	}
	r := &gameserver.Runner{
		Matches: []*gameserver.Match{match},
		OnOverrun: func(m *gameserver.Match, lag time.Duration, missed int) {
			log.Printf("match %q overran its tick by %v (%d missed)", m.Name, lag, missed)
		},
	}
	if err := r.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
