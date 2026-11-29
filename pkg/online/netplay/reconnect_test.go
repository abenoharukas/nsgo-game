package netplay

import (
	"context"
	"testing"
	"time"
)

func TestReconnectSupervisor(t *testing.T) {
	s := &ReconnectSupervisor{MaxAttempts: 3, BaseDelay: time.Nanosecond}
	n := 0
	e := s.Run(context.Background(), func(context.Context) error {
		n++
		if n < 2 {
			return context.Canceled
		}
		return nil
	})
	if e != nil || s.State != StateConnected {
		t.Fatal(e, s)
	}
}
