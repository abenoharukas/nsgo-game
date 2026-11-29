package netplay

import (
	"context"
	"errors"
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
	if e != nil || s.State != StateConnected || s.Attempts != 2 {
		t.Fatal(e, s)
	}
}

func TestReconnectSupervisorRejectsNilConnect(t *testing.T) {
	var s ReconnectSupervisor
	if err := s.Run(context.Background(), nil); !errors.Is(err, ErrReconnectNil) {
		t.Fatalf("Run(nil) = %v, want ErrReconnectNil", err)
	}
}
