package debug

import (
	"bytes"
	"testing"
)

func TestHeapProfile(t *testing.T) {
	var b bytes.Buffer
	if err := WriteHeapProfile(&b); err != nil || b.Len() == 0 {
		t.Fatal(err)
	}
}
