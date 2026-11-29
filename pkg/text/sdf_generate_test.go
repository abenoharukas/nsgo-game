package text

import "testing"

func TestGenerateSDF(t *testing.T) {
	a := []uint8{0, 0, 0, 0, 255, 255, 0, 0, 255, 255, 0, 0, 0, 0, 0, 0}
	s := GenerateSDF(a, 4, 4, 2)
	if len(s) != 16 || s[0] >= 128 || s[1] >= 128 {
		t.Fatalf("%v", s)
	}
	if s[5] <= 128 {
		t.Fatalf("inside distance %d", s[5])
	}
}
