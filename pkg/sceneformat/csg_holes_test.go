package sceneformat_test

import (
	"fmt"
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"strings"
	"testing"
)

func TestCSGPolygonHolesValidateAndRoundTrip(t *testing.T) {
	scene := []byte("version: 4\nlayers:\n- name: world\n  objects:\n  - id: washer\n    csg:\n      shape: polygon\n      depth: 1\n      points: [[-2,-2],[2,-2],[2,2],[-2,2]]\n      holes:\n      - [[-1,-1],[-1,1],[1,1],[1,-1]]\n")
	doc, err := sceneformat.Parse(scene)
	if err != nil {
		t.Fatal(err)
	}
	out, err := sceneformat.Encode(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "holes:") {
		t.Fatalf("encoded scene omitted holes: %s", out)
	}
}
func TestCSGPolygonHoleErrors(t *testing.T) {
	base := "version: 4\nlayers:\n- name: world\n  objects:\n  - id: x\n    csg: {shape: polygon, depth: 1, points: [[-2,-2],[2,-2],[2,2],[-2,2]], holes: %s}\n"
	for _, tc := range []struct{ name, holes, want string }{
		{"outside", "[[[3,0],[4,1],[3,2]]]", "strictly inside"},
		{"touch", "[[[-2,-1],[-1,-1],[-1,0],[-2,0]]]", "strictly inside"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := sceneformat.Parse([]byte(fmt.Sprintf(base, tc.holes)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v want %q", err, tc.want)
			}
		})
	}
}
