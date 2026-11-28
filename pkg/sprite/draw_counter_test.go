package sprite

import "testing"

func TestDrawCounterReset(t *testing.T) {
	c := &DrawCounter{}
	c.single("mirror")
	c.atlas(3)
	if c.SingleCalls != 1 || c.AtlasCalls != 3 || c.Reasons["mirror"] != 1 {
		t.Fatalf("%+v", c)
	}
	c.Reset()
	if c.SingleCalls != 0 || c.AtlasCalls != 0 {
		t.Fatal("not reset")
	}
}
