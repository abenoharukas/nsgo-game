package l10n

import "testing"

func TestPseudoLocale(t *testing.T) {
	if got := PseudoLocale("Save {name}"); got != "[SÅvË {nÅmË}]" {
		t.Fatal(got)
	}
}
