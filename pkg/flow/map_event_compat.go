package flow

import (
	"bytes"
	"fmt"
	"go.yaml.in/yaml/v3"
)

type MapEventDoc struct {
	Version int            `yaml:"version"`
	Pages   []MapEventPage `yaml:"pages"`
}
type MapEventPage struct {
	When     map[string]any   `yaml:"when,omitempty"`
	Trigger  string           `yaml:"trigger"`
	Sprite   string           `yaml:"sprite,omitempty"`
	Commands []map[string]any `yaml:"commands,omitempty"`
}

type Event = MapEventDoc

func ParseEvent(data []byte) (*MapEventDoc, error) { d, e := ParseMapEvent(data); return &d, e }
func EncodeEvent(d *MapEventDoc) ([]byte, error) {
	if d == nil {
		return nil, fmt.Errorf("flow: nil event")
	}
	return EncodeMapEvent(*d)
}
func (d *MapEventDoc) SelectPage(switches map[string]bool) (MapEventPage, bool) {
	var out MapEventPage
	ok := false
	for _, p := range d.Pages {
		match := true
		if v, exists := p.When["self"]; exists {
			m, _ := v.(map[string]any)
			name, _ := m["opened"].(string)
			want, _ := m["is"].(bool)
			if name != "" && switches[name] != want {
				match = false
			}
		}
		if match {
			out = p
			ok = true
		}
	}
	return out, ok
}

func ParseMapEvent(data []byte) (MapEventDoc, error) {
	var d MapEventDoc
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil {
		return d, err
	}
	if d.Version != 1 || len(d.Pages) == 0 {
		return d, fmt.Errorf("flow: invalid map event")
	}
	return d, nil
}
func EncodeMapEvent(d MapEventDoc) ([]byte, error) { return yaml.Marshal(d) }
