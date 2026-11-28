package gameui

import "testing"

func TestAccessibleNodeNames(t *testing.T) {
	if !(AccessibleNode{Role: AccessibleButton, Name: "Save"}).Accessible() {
		t.Fatal()
	}
	if !(AccessibleNode{Role: AccessibleButton}.RequiresName()) {
		t.Fatal()
	}
	if (AccessibleNode{Role: AccessibleButton, Hidden: true}).RequiresName() {
		t.Fatal()
	}
}
