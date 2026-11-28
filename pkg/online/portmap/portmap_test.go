package portmap

import (
	"context"
	"testing"
)

func TestOpenValidation(t *testing.T) {
	if _, e := Open(context.Background(), Request{}); e != ErrRefused {
		t.Fatal(e)
	}
}
