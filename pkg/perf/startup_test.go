package perf

import (
	"os"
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

func TestLoadStartupBudget(t *testing.T) {
	path := t.TempDir() + "/startup.json"
	if err := os.WriteFile(path, []byte(`{"firstDrawMs":2,"playableMs":5}`), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := LoadStartupBudget(path)
	if err != nil || b.PlayableMS != 5 {
		t.Fatalf("LoadStartupBudget = %+v, %v", b, err)
	}
	if os.WriteFile(path, []byte(`{"unknown":1}`), 0o644) != nil {
		t.Fatal("write")
	}
	if _, err := LoadStartupBudget(path); err == nil {
		t.Fatal("accepted unknown field")
	}
}
