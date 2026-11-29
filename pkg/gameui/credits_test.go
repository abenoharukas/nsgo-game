package gameui

import "testing"

func TestCreditsSorted(t *testing.T) {
	m := CreditsModel{Entries: []CreditEntry{{Name: "z"}, {Name: "a"}}}
	if m.Sorted()[0].Name != "a" {
		t.Fatal()
	}
}
