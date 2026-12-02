package entities_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/nsgo-dev/game/pkg/entities"
)

type resourceScore struct {
	Value int `json:"value"`
}
type resourceFlags struct {
	Enabled bool `json:"enabled"`
}

func TestResourcesClearResetAndSnapshot(t *testing.T) {
	w := entities.NewWorld()
	if err := entities.RegisterResourceCodec[resourceScore](w, "score"); err != nil {
		t.Fatal(err)
	}
	entities.SetResource(w, resourceScore{Value: 42})
	entities.SetResource(w, resourceFlags{Enabled: true})
	w.Clear()
	if got, ok := entities.Resource[resourceScore](w); !ok || got.Value != 42 {
		t.Fatalf("Clear resource = %v, %v", got, ok)
	}
	snap, err := w.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Resources) != 1 || snap.Resources[0].Name != "score" {
		t.Fatalf("resources = %+v", snap.Resources)
	}
	data, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	var loaded entities.WorldSnapshot
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	v := entities.NewWorld()
	if err := entities.RegisterResourceCodec[resourceScore](v, "score"); err != nil {
		t.Fatal(err)
	}
	if err := v.Restore(loaded); err != nil {
		t.Fatal(err)
	}
	if got, ok := entities.Resource[resourceScore](v); !ok || got.Value != 42 {
		t.Fatalf("restored resource = %v, %v", got, ok)
	}
	w.Reset()
	if _, ok := entities.Resource[resourceScore](w); ok {
		t.Fatal("Reset retained resource")
	}
}

func TestResourceRestoreRejectsUnknownAtomically(t *testing.T) {
	w := entities.NewWorld()
	if err := entities.RegisterResourceCodec[resourceScore](w, "score"); err != nil {
		t.Fatal(err)
	}
	entities.SetResource(w, resourceScore{Value: 7})
	before, _ := w.Snapshot()
	bad := entities.WorldSnapshot{Resources: []entities.ResourceSnapshot{{Name: "missing", Data: json.RawMessage(`{}`)}}}
	if err := w.Restore(bad); !errors.Is(err, entities.ErrUnknownCodec) {
		t.Fatalf("err = %v", err)
	}
	after, _ := w.Snapshot()
	if len(after.Resources) != len(before.Resources) || string(after.Resources[0].Data) != string(before.Resources[0].Data) {
		t.Fatalf("failed restore changed resources: before=%+v after=%+v", before.Resources, after.Resources)
	}
}
