package gameui

import "testing"

func TestCreditsValid(t *testing.T) {
	if !(Credits{Title: "Game", Version: "1"}).Valid() {
		t.Fatal()
	}
	if (Credits{Version: "1"}).Valid() {
		t.Fatal()
	}
}
