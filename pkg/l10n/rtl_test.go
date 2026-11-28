package l10n

import (
	"slices"
	"testing"
)

func TestMirrorRectAndReadingOrder(t *testing.T) {
	if got := MirrorRect(100, 10, 20); got != 70 {
		t.Fatalf("MirrorRect=%v", got)
	}
	if got := ReadingOrder(3, true); !slices.Equal(got, []int{2, 1, 0}) {
		t.Fatalf("order=%v", got)
	}
}
