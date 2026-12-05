package sceneformat

import "testing"

func TestJoint3DComponentSchema(t *testing.T) {
	c := Joint3DComponent()
	if c.Name != Joint3DComponentName {
		t.Fatalf("name=%q", c.Name)
	}
	if len(c.Fields) < 10 {
		t.Fatalf("fields=%d", len(c.Fields))
	}
	found := false
	for _, f := range c.Fields {
		if f.Name == "kind" {
			found = true
			if len(f.Enum) != 7 {
				t.Fatalf("kinds=%v", f.Enum)
			}
		}
	}
	if !found {
		t.Fatal("missing kind")
	}
}
