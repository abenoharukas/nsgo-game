package mergegame_test

import (
	"github.com/nsgo-dev/game/pkg/mergegame"
	"strings"
	"testing"
)

func TestRoundTripAndNext(t *testing.T) {
	d := mergegame.Document{Version: 1, Chains: []mergegame.Chain{{ID: "plants", Tiers: []mergegame.Tier{{ID: "seed", Value: 1}, {ID: "sprout", Value: 3}, {ID: "tree", Value: 10}}}}}
	data, err := mergegame.Encode(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := mergegame.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if next, ok := got.Next("plants", "seed"); !ok || next.ID != "sprout" {
		t.Fatalf("next = %#v,%v", next, ok)
	}
	if _, ok := got.Next("plants", "tree"); ok {
		t.Fatal("final tier has a next tier")
	}
}

func TestParseRejectsUnknownAndDuplicateData(t *testing.T) {
	_, err := mergegame.Parse([]byte("version: 1\nchains:\n- id: plants\n  tiers:\n  - id: seed\n    value: 1\n    typo: true\n  - id: tree\n    value: 2\n"))
	if err == nil || !strings.Contains(err.Error(), `unknown field "typo"`) {
		t.Fatalf("error = %v", err)
	}
	_, err = mergegame.Parse([]byte("version: 1\nchains:\n- id: plants\n  tiers:\n  - id: seed\n    value: 1\n  - id: seed\n    value: 2\n"))
	if err == nil || !strings.Contains(err.Error(), "repeats tier") {
		t.Fatalf("error = %v", err)
	}
}
