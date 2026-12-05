package cutscene

import (
	"strings"
	"testing"
)

func TestDriverTrackValidation(t *testing.T) {
	base := `version: 2
kind: timeline
length: 1s
tracks:
  - kind: driver
    target: wheel
    property: rotZ
    expr: "cart.x + 1"
    clips:
      - start: 0s
        duration: 1s
`
	if _, err := Parse([]byte(base)); err != nil {
		t.Fatalf("valid driver: %v", err)
	}
	for _, tc := range []struct{ name, extra string }{{"missing target", "target: \"\""}, {"missing property", "property: \"\""}, {"missing expr", "expr: \"\""}, {"bad expr", "expr: \"cart.+\""}} {
		t.Run(tc.name, func(t *testing.T) {
			s := base
			if tc.name == "missing target" {
				s = `version: 2\nkind: timeline\nlength: 1s\ntracks:\n  - kind: driver\n    property: x\n    expr: "1"\n    clips:\n      - start: 0s\n        duration: 1s\n`
			} else {
				key := strings.Split(tc.extra, ":")[0]
				s = strings.Replace(s, "    "+key+": rotZ\n", "    "+tc.extra+"\n", 1)
				s = strings.Replace(s, "    expr: \"cart.x + 1\"", "    "+tc.extra, 1)
			}
			if _, err := Parse([]byte(s)); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestDriverTrackRejectsUnknownProperty(t *testing.T) {
	s := `version: 2
kind: timeline
length: 1s
tracks:
  - kind: driver
    target: wheel
    property: notAChannel
    expr: "1"
    clips:
      - start: 0s
        duration: 1s
`
	if _, err := Parse([]byte(s)); err == nil || !strings.Contains(err.Error(), "property") {
		t.Fatalf("expected property validation error, got %v", err)
	}
}
