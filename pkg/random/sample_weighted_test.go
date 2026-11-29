package random_test

import (
	"github.com/nsgo-dev/game/pkg/random"
	"testing"
)

func TestSampleWeightedDistinctAndDeterministic(t *testing.T) {
	a, b := random.New(9), random.New(9)
	x, y := a.SampleWeighted([]float64{1, 2, 3, 4}, 3), b.SampleWeighted([]float64{1, 2, 3, 4}, 3)
	if len(x) != 3 || len(y) != 3 {
		t.Fatal(x, y)
	}
	seen := map[int]bool{}
	for _, i := range x {
		if seen[i] {
			t.Fatal("duplicate")
		}
		seen[i] = true
	}
	for i := range x {
		if x[i] != y[i] {
			t.Fatalf("seed mismatch %v %v", x, y)
		}
	}
}

func TestSampleWeightedRejectsInvalidWeightsEvenWhenEmpty(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("SampleWeighted accepted a negative weight with k=0")
		}
	}()
	random.New(1).SampleWeighted([]float64{-1}, 0)
}
