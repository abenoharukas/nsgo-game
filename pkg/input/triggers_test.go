package input_test

import (
	"github.com/nsgo-dev/game/pkg/input"
	"testing"
)

func TestTriggerSpecValidation(t *testing.T) {
	for _, x := range []input.TriggerSpec{{Kind: input.TriggerHold, TimeMillis: 500}, {Kind: input.TriggerChord, With: "shift"}, {Kind: input.TriggerRepeat, IntervalMillis: 100}} {
		if err := x.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	if err := (input.TriggerSpec{Kind: input.TriggerRepeat}).Validate(); err == nil {
		t.Fatal("repeat without interval accepted")
	}
}
