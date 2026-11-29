package compliance

import (
	"testing"
	"time"
)

func TestLimitsAndPayments(t *testing.T) {
	if got, ok := LimitsForAge(7); !ok || got != (Limits{0, 0}) {
		t.Fatal(got)
	}
	if !PaymentAllowed(10, 50, 150) || PaymentAllowed(10, 51, 150) || PaymentAllowed(10, 1, 200) {
		t.Fatal("payment limits")
	}
}
func TestMinorPlayWindow(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	fri := time.Date(2026, 11, 27, 20, 30, 0, 0, loc)
	if !MinorPlayWindow(fri, nil) {
		t.Fatal("friday window refused")
	}
	if MinorPlayWindow(fri.Add(time.Hour), nil) {
		t.Fatal("after window accepted")
	}
	mon := time.Date(2026, 11, 30, 20, 30, 0, 0, loc)
	if MinorPlayWindow(mon, map[string]bool{"2026-11-30": false}) {
		t.Fatal("weekday accepted")
	}
	if !MinorPlayWindow(mon, map[string]bool{"2026-11-30": true}) {
		t.Fatal("holiday refused")
	}
}
