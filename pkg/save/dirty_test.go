package save

import "testing"

func TestDirtyState(t *testing.T) {
	if (DirtyState{}).Decide(false) != CloseAllow {
		t.Fatal()
	}
	if (DirtyState{Dirty: true}).Decide(false) != ClosePrompt {
		t.Fatal()
	}
	if (DirtyState{Dirty: true}).Decide(true) != CloseSave {
		t.Fatal()
	}
}
