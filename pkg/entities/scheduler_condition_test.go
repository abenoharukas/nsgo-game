package entities

import (
	"testing"
	"time"
)

func TestSchedulerRunIfSkipsWithoutChangingOrder(t *testing.T) {
	s := NewScheduler()
	n := 0
	_ = s.AddSystem("a", func(*World, time.Duration) { n++ }, RunIf(func(*World) bool { return false }))
	_ = s.AddSystem("b", func(*World, time.Duration) { n++ })
	if err := s.Step(NewWorld(), 0); err != nil {
		t.Fatal(err)
	}
	if n != 1 || s.String() != "a -> b" {
		t.Fatalf("n=%d order=%s", n, s)
	}
}

func TestSchedulerConditionCombinators(t *testing.T) {
	w := NewWorld()
	if !Not(func(*World) bool { return false })(w) {
		t.Fatal("Not did not invert condition")
	}
	if !And(func(*World) bool { return true }, func(*World) bool { return true })(w) {
		t.Fatal("And rejected passing conditions")
	}
	if And(func(*World) bool { return true }, func(*World) bool { return false })(w) {
		t.Fatal("And accepted a failing condition")
	}
	if !Or(func(*World) bool { return false }, func(*World) bool { return true })(w) {
		t.Fatal("Or rejected a passing condition")
	}
}
