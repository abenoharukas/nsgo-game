package sqlitestore_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/online/leaderboard/selfhost"
	"github.com/nsgo-dev/game/pkg/online/leaderboard/selfhost/sqlitestore"
)

func TestConcurrentBestScore(t *testing.T) {
	ctx := context.Background()
	s, err := sqlitestore.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Configure([]selfhost.Board{{Name: "scores", Order: selfhost.Descending}})
	var wg sync.WaitGroup
	for i := int64(1); i <= 32; i++ {
		wg.Add(1)
		go func(score int64) {
			defer wg.Done()
			if err := s.Save(ctx, selfhost.Record{Board: "scores", Period: "all", Account: "ada", Score: score, Achieved: time.Unix(score, 0)}); err != nil {
				t.Errorf("save: %v", err)
			}
		}(i)
	}
	wg.Wait()
	records, err := s.Records(ctx, "scores", "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Score != 32 {
		t.Fatalf("records=%+v", records)
	}
}

func TestBestScoreKeepsTieAndRejectsWorseRetry(t *testing.T) {
	s, err := sqlitestore.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.Configure([]selfhost.Board{{Name: "scores", Order: selfhost.Descending}})
	first := selfhost.Record{Board: "scores", Period: "all", Account: "ada", Score: 10, Achieved: time.Unix(20, 0)}
	if err := s.Save(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(context.Background(), selfhost.Record{Board: "scores", Period: "all", Account: "ada", Score: 10, Achieved: time.Unix(10, 0)}); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(context.Background(), selfhost.Record{Board: "scores", Period: "all", Account: "ada", Score: 9, Achieved: time.Unix(1, 0)}); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Records(context.Background(), "scores", "all")
	if err != nil || len(rows) != 1 || !rows[0].Achieved.Equal(first.Achieved) {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
}
