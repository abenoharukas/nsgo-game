package inventory_test

import (
	"github.com/nsgo-dev/game/pkg/inventory"
	"github.com/nsgo-dev/game/pkg/jsonschema"
	"testing"
)

func TestSchemaCatalogShape(t *testing.T) {
	s, err := inventory.Schema(jsonschema.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if s.Property("version") == nil || s.Property("items") == nil {
		t.Fatalf("schema properties = %+v", s.Properties)
	}
	if s.AdditionalProperties == nil {
		t.Fatal("schema allows unknown fields")
	}
	items := s.Property("items")
	if items == nil || items.Items == nil || len(items.Items.Types) == 0 || items.Items.Types[0] != jsonschema.TypeObject {
		t.Fatalf("items schema = %+v, want array of item objects", items)
	}
}
