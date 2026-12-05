package cutscene

import (
	"strings"
	"testing"
)

func TestDriverTrackRequiresFields(t *testing.T) {
	for _, field := range []string{"target", "property", "expr"} {
		raw := "version: 2\nkind: timeline\nlength: 1s\ntracks:\n  - kind: driver\n    target: wheel\n    property: x\n    expr: wheel.x\n"
		raw = strings.Replace(raw, "    "+field+": "+map[string]string{"target": "wheel", "property": "x", "expr": "wheel.x"}[field]+"\n", "", 1)
		_, err := Parse([]byte(raw))
		if err == nil {
			t.Fatalf("expected missing %s error", field)
		}
		if !strings.Contains(err.Error(), field) {
			t.Fatalf("error %q does not name %s", err, field)
		}
	}
}
