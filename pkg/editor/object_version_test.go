package editor

import "testing"

func TestObjectVersionChangesOnlyWithObjectContent(t *testing.T) {
	ed, err := NewDemo()
	if err != nil {
		t.Fatal(err)
	}
	before := ed.ObjectVersion("hero")
	if before == "" {
		t.Fatal("missing object version")
	}
	if err := ed.MoveObject("hero", 12, 3); err != nil {
		t.Fatal(err)
	}
	if after := ed.ObjectVersion("hero"); after == before {
		t.Fatal("object version did not change")
	}
	if got := ed.ObjectVersion("missing"); got != "" {
		t.Fatalf("missing object version %q", got)
	}
}
