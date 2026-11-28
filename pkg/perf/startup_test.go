package perf

import (
	"testing"
	"time"
)

func TestStartupMarksAndBudget(t *testing.T) {
	now := time.Unix(0, 0)
	s := NewStartup(func() time.Time { return now })
	now = now.Add(100 * time.Millisecond)
	s.MarkFirstDraw()
	now = now.Add(50 * time.Millisecond)
	s.MarkPlayable()
	g := s.Snapshot()
	if g.FirstDrawMS != 100 || g.PlayableMS != 150 {
		t.Fatalf("%+v", g)
	}
	if err := (StartupBudget{PlayableMS: 100}).Check(g); err == nil {
		t.Fatal("budget passed")
	}
}
