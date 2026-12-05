package sceneformat_test

import (
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"testing"
)

func TestSmokeDomainRoundTripAndValidation(t *testing.T) {
	y := `version: 4
layers:
- name: world
  objects:
  - id: plume
    smokeDomain:
      resolution: 32
      stepRate: 24
      boundary: open
      color: '#999999'
      sources:
      - object: plume
        shape: sphere
        rate: 2
`
	d, e := sceneformat.Parse([]byte(y))
	if e != nil {
		t.Fatal(e)
	}
	if d.Layers[0].Objects[0].SmokeDomain.Resolution != 32 {
		t.Fatal("resolution")
	}
	if _, e = sceneformat.Encode(d); e != nil {
		t.Fatal(e)
	}
}
func TestSmokeDomainRejectsInvalidResolution(t *testing.T) {
	o := &sceneformat.ObjectDoc{ID: "x", SmokeDomain: &sceneformat.SmokeDomainDoc{Resolution: 129}}
	if e := sceneformat.CheckObjectSmokeDomain(o); e == nil {
		t.Fatal("expected error")
	}
}
