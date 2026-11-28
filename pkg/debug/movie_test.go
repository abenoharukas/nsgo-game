package debug

import "testing"

func TestMovieOptions(t *testing.T) {
	if (MovieOptions{Dir: "out", FPS: 60}).Validate() != nil {
		t.Fatal()
	}
	if (MovieOptions{FPS: 60}).Validate() == nil {
		t.Fatal()
	}
}
