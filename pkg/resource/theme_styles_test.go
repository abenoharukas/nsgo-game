package resource_test

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"testing"
)

func TestThemeStylesRoundTrip(t *testing.T) {
	th, err := resource.ParseAs[*resource.Theme]([]byte("type: theme\nversion: 1\nstyleBoxes:\n  button: {kind: flat, fill: '#223344', radius: 6}\ntypes:\n  button:\n    normal: {box: button, textColor: '#fff'}\nvariations:\n  danger: {base: button, normal: {box: danger}}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if th.StyleBoxes["button"].Kind != "flat" || th.Variations["danger"].Base != "button" {
		t.Fatal("styles not decoded")
	}
	if _, err := resource.Encode(th); err != nil {
		t.Fatal(err)
	}
}
