package netplay

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"
)

// ErrReconnectNil reports a supervisor run without a connection function.
var ErrReconnectNil = errors.New("netplay: nil reconnect function")

// ReconnectState reports the supervisor's current connection phase.
type ReconnectState uint8

const (
	// StateConnected reports that connect succeeded.
	StateConnected ReconnectState = iota
	// StateReconnecting reports that another attempt will follow a backoff.
	StateReconnecting
	// StateFailed reports that retries ended or the context was canceled.
	StateFailed
)

// ReconnectSupervisor retries a connection function off the caller's loop
// according to MaxAttempts and BaseDelay.
type ReconnectSupervisor struct {
	// MaxAttempts is the number of calls to connect, five when zero or negative.
	MaxAttempts int
	// BaseDelay is the initial backoff, 250 milliseconds when zero or negative.
	BaseDelay time.Duration
	// State is the latest connection phase.
	State ReconnectState
	// Attempts is the number of completed attempts.
	Attempts int
}

// Run calls connect until it succeeds, the context ends or MaxAttempts is
// reached. Delays use capped exponential backoff with jitter.
func (s *ReconnectSupervisor) Run(ctx context.Context, connect func(context.Context) error) error {
	if s == nil || connect == nil {
		if connect == nil {
			return ErrReconnectNil
		}
		return context.Canceled
	}
	if s.MaxAttempts <= 0 {
		s.MaxAttempts = 5
	}
	if s.BaseDelay <= 0 {
		s.BaseDelay = 250 * time.Millisecond
	}
	for s.Attempts < s.MaxAttempts {
		s.Attempts++
		if err := connect(ctx); err == nil {
			s.State = StateConnected
			return nil
		}
		if s.Attempts >= s.MaxAttempts {
			break
		}
		s.State = StateReconnecting
		d := s.BaseDelay * time.Duration(1<<minInt(s.Attempts-1, 5))
		d += time.Duration(rand.Float64() * float64(s.BaseDelay))
		select {
		case <-ctx.Done():
			s.State = StateFailed
			return ctx.Err()
		case <-time.After(d):
		}
	}
	s.State = StateFailed
	return context.DeadlineExceeded
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
