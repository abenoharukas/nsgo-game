package entities_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/entities"
)

func TestSchedulerEveryRunsOnCadenceWithAccumulatedDt(t *testing.T) {
	w := entities.NewWorld()
	s := entities.NewScheduler()
	var order []string
	var slowDts []time.Duration
	if err := s.AddSystem("fast", func(*entities.World, time.Duration) { order = append(order, "fast") }); err != nil {
		t.Fatal(err)
	}
	if err := s.AddSystem("slow", func(_ *entities.World, dt time.Duration) {
		order = append(order, "slow")
		slowDts = append(slowDts, dt)
	}, entities.Every(3), entities.Before("fast")); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 7; i++ {
		if err := s.Step(w, time.Duration(i)*time.Millisecond); err != nil {
			t.Fatal(err)
		}
	}
	// Steps 1, 4 and 7 run slow; it receives step 1's dt, then the sums of steps 2-4 and 5-7.
	wantDts := []time.Duration{1 * time.Millisecond, 9 * time.Millisecond, 18 * time.Millisecond}
	if !reflect.DeepEqual(slowDts, wantDts) {
		t.Fatalf("slow dts = %v, want %v", slowDts, wantDts)
	}
	wantOrder := []string{"slow", "fast", "fast", "fast", "slow", "fast", "fast", "fast", "slow", "fast"}
	if !reflect.DeepEqual(order, wantOrder) {
		t.Fatalf("order = %v, want %v", order, wantOrder)
	}
}

func TestSchedulerEveryOneOrLessRunsEveryStep(t *testing.T) {
	w := entities.NewWorld()
	s := entities.NewScheduler()
	runs := map[string]int{}
	for _, n := range []int{-1, 0, 1} {
		name := "every" + string(rune('a'+n+1))
		if err := s.AddSystem(name, func(*entities.World, time.Duration) { runs[name]++ }, entities.Every(n)); err != nil {
			t.Fatal(err)
		}
	}
	for range 4 {
		if err := s.Step(w, time.Millisecond); err != nil {
			t.Fatal(err)
		}
	}
	for name, got := range runs {
		if got != 4 {
			t.Fatalf("%s ran %d times, want 4", name, got)
		}
	}
	if len(runs) != 3 {
		t.Fatalf("runs = %v, want three systems", runs)
	}
}

func TestSchedulerEveryStepDoesNotAllocate(t *testing.T) {
	w := entities.NewWorld()
	s := entities.NewScheduler()
	if err := s.AddSystem("slow", func(*entities.World, time.Duration) {}, entities.Every(4)); err != nil {
		t.Fatal(err)
	}
	if err := s.Build(); err != nil {
		t.Fatal(err)
	}
	if allocs := testing.AllocsPerRun(100, func() { _ = s.Step(w, time.Millisecond) }); allocs != 0 {
		t.Fatalf("Step allocs = %v, want 0", allocs)
	}
}
