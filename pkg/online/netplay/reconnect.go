package netplay

import (
	"context"
	"math/rand/v2"
	"time"
)

type ReconnectState uint8

const (
	StateConnected ReconnectState = iota
	StateReconnecting
	StateFailed
)

type ReconnectSupervisor struct {
	MaxAttempts int
	BaseDelay   time.Duration
	State       ReconnectState
	Attempts    int
}

func (s *ReconnectSupervisor) Run(ctx context.Context, connect func(context.Context) error) error {
	if s == nil {
		return context.Canceled
	}
	if s.MaxAttempts <= 0 {
		s.MaxAttempts = 5
	}
	if s.BaseDelay <= 0 {
		s.BaseDelay = 250 * time.Millisecond
	}
	for s.Attempts = 0; s.Attempts < s.MaxAttempts; s.Attempts++ {
		if err := connect(ctx); err == nil {
			s.State = StateConnected
			return nil
		}
		s.State = StateReconnecting
		d := s.BaseDelay * time.Duration(1<<minInt(s.Attempts, 5))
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
