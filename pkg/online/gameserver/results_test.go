package gameserver

import (
	"context"
	"errors"
	"testing"
)

type scoreSink struct {
	fail bool
	got  []ScoreGrant
}

func (s *scoreSink) Deliver(_ context.Context, g ScoreGrant) error {
	if s.fail {
		return errors.New("temporary outage")
	}
	s.got = append(s.got, g)
	return nil
}

func TestResultsCommitIsIdempotentAndAtomic(t *testing.T) {
	b := NewResultsBackend()
	r := ResultCommit{MatchID: "room:1", Records: []RecordGrant{{Key: "xp:a", Version: 1, Value: []byte("won")}}, Wallet: []WalletGrant{{Account: "a", Currency: "coin", Amount: 5}}, Scores: []ScoreGrant{{Board: "b", Account: "a", Score: 10}}}
	got, e := b.Commit(context.Background(), r)
	if e != nil || !got.Applied {
		t.Fatalf("commit=%+v %v", got, e)
	}
	got, e = b.Commit(context.Background(), r)
	if e != nil || got.Applied {
		t.Fatalf("retry=%+v %v", got, e)
	}
	r.MatchID = "other"
	r.Records[0].Version = 2
	if _, e = b.Commit(context.Background(), r); !errors.Is(e, ErrResultConflict) {
		t.Fatalf("conflict=%v", e)
	}
	if got := b.Balance("a", "coin"); got != 5 {
		t.Fatalf("conflicting commit changed wallet to %d", got)
	}
	if got, ok := b.BestScore("b", "a"); !ok || got != 10 {
		t.Fatalf("score=(%d,%v)", got, ok)
	}
}

func TestResultsRetryComparesPayloadAndCopiesRecordBytes(t *testing.T) {
	b := NewResultsBackend()
	value := []byte("won")
	r := ResultCommit{MatchID: "m", Records: []RecordGrant{{Key: "k", Version: 1, Value: value}}}
	if _, err := b.Commit(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	value[0] = 'x'
	if _, err := b.Commit(context.Background(), r); !errors.Is(err, ErrResultConflict) {
		t.Fatalf("mutated retry error=%v, want conflict", err)
	}
	record, ok := b.Record("k")
	if !ok || string(record.Value) != "won" {
		t.Fatalf("record=%+v, want original value", record)
	}
}

func TestResultsOutboxRetriesAfterDeliveryFailure(t *testing.T) {
	b := NewResultsBackend()
	result := ResultCommit{MatchID: "m", Scores: []ScoreGrant{{Board: "ranked", Account: "a", Score: 7}}}
	if _, err := b.Commit(context.Background(), result); err != nil {
		t.Fatal(err)
	}
	sink := &scoreSink{fail: true}
	if err := b.DeliverScores(context.Background(), sink); err == nil {
		t.Fatal("outage was ignored")
	}
	if len(b.PendingScores()) != 1 {
		t.Fatalf("pending after outage = %d, want 1", len(b.PendingScores()))
	}
	sink.fail = false
	if err := b.DeliverScores(context.Background(), sink); err != nil {
		t.Fatal(err)
	}
	if len(sink.got) != 1 || len(b.PendingScores()) != 0 {
		t.Fatalf("delivered=%v pending=%v", sink.got, b.PendingScores())
	}
}

func TestResultsRejectsInvalidGrantBeforeMutation(t *testing.T) {
	b := NewResultsBackend()
	_, err := b.Commit(context.Background(), ResultCommit{MatchID: "m", Records: []RecordGrant{{Key: ""}}, Wallet: []WalletGrant{{Account: "a", Currency: "coin", Amount: 5}}})
	if !errors.Is(err, ErrResultInvalid) {
		t.Fatalf("err=%v, want ErrResultInvalid", err)
	}
	if got := b.Balance("a", "coin"); got != 0 || b.Has("m") {
		t.Fatalf("invalid result mutated backend: balance=%d committed=%v", got, b.Has("m"))
	}
}
