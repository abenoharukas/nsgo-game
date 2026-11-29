package random_test

import (
	"github.com/nsgo-dev/game/pkg/random"
	"slices"
	"testing"
)

func TestSampleWeightedDistinctAndDeterministic(t *testing.T) {
	a := random.New(42)
	b := random.New(42)
	got := random.SampleWeighted(a, []float64{1, 2, 3, 4}, 3, nil)
	want := random.SampleWeighted(b, []float64{1, 2, 3, 4}, 3, nil)
	if !slices.Equal(got, want) {
		t.Fatalf("same seed: %v != %v", got, want)
	}
	seen := map[int]bool{}
	for _, i := range got {
		if seen[i] {
			t.Fatalf("duplicate %v", got)
		}
		seen[i] = true
	}
}
func TestSampleWeightedStopsWhenWeightsExhausted(t *testing.T) {
	s := random.New(1)
	if got := random.SampleWeighted(s, []float64{0, 0}, 3, nil); got != nil {
		t.Fatalf("got %v", got)
	}
}
