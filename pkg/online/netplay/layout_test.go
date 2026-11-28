package netplay

import "testing"

func TestEntityLayoutModes(t *testing.T) {
	l := EntityLayout{Kind: 1, Name: "soldier", Fields: []FieldLayout{{Name: "pos", Type: "vec3", Sync: SyncAlways, Interpolate: InterpolateLinear, Every: 2}}}
	if l.Fields[0].Sync != SyncAlways || l.Fields[0].Every != 2 {
		t.Fatal(l)
	}
}
