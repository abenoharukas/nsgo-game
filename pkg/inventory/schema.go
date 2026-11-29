package inventory

import (
	"github.com/nsgo-dev/game/pkg/jsonschema"
	"reflect"
)

func reflectItemType() reflect.Type { return reflect.TypeOf([]ItemDef{}) }

// Schema returns the draft-07 JSON Schema for an item catalog. The schema
// requires version 1 and rejects unknown top-level and item fields.
func Schema(opts jsonschema.Options) (*jsonschema.Schema, error) {
	items, err := jsonschema.Reflect(reflectItemType(), opts)
	if err != nil {
		return nil, err
	}
	return &jsonschema.Schema{
		Schema: jsonschema.Draft07,
		ID:     opts.ID,
		Title:  opts.Title,
		Types:  []jsonschema.Type{jsonschema.TypeObject},
		Properties: []jsonschema.Property{
			{Name: "version", Schema: &jsonschema.Schema{Types: []jsonschema.Type{jsonschema.TypeInteger}, Const: CurrentVersion}},
			{Name: "items", Schema: &jsonschema.Schema{Types: []jsonschema.Type{jsonschema.TypeArray, jsonschema.TypeNull}, Items: items}},
		},
		Required: []string{"version"}, AdditionalProperties: jsonschema.False(), Definitions: items.Definitions,
	}, nil
}
