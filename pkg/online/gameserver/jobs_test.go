package gameserver

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestAsyncJobCallbackRunsBeforeNextUpdate(t *testing.T) {
	var updates atomic.Int32
	var callback atomic.Int32
	m := &Match{Rate: 200}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m.Update = func(time.Duration) {
		switch updates.Add(1) {
		case 1:
			Go(m, func(context.Context) (int, error) { return 7, nil }, func(value int, err error) {
				if err != nil || value != 7 {
					t.Errorf("callback = (%d, %v), want (7, nil)", value, err)
				}
				callback.Store(1)
			})
		case 2:
			if callback.Load() != 1 {
				t.Error("callback did not run before second update")
			}
			cancel()
		}
	}
	if err := (&Runner{Matches: []*Match{m}}).Run(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestAsyncJobPanicIsDelivered(t *testing.T) {
	m := &Match{MaxPending: 2}
	got := make(chan error, 1)
	Go(m, func(context.Context) (string, error) {
		panic("boom")
	}, func(_ string, err error) { got <- err })
	for m.jobs.pendingCount() > 0 {
		select {
		case result := <-m.jobs.done:
			m.jobs.process(result, func(fn func()) { fn() })
		case <-time.After(time.Second):
			t.Fatal("panic job did not finish")
		}
	}
	select {
	case err := <-got:
		var panicErr *PanicError
		if !errors.As(err, &panicErr) || panicErr.Value != "boom" {
			t.Fatalf("error = %v, want PanicError boom", err)
		}
	default:
		t.Fatal("panic callback did not run")
	}
}

func TestSerialQueuePreservesOrder(t *testing.T) {
	m := &Match{MaxPending: 4}
	q := m.Serial("player")
	firstRelease := make(chan struct{})
	var calls []int
	var callbackCount atomic.Int32
	q.Go(func(context.Context) error {
		<-firstRelease
		return nil
	}, func(err error) {
		if err != nil {
			t.Errorf("first job error = %v", err)
		}
		calls = append(calls, 1)
		callbackCount.Add(1)
	})
	q.Go(func(context.Context) error {
		calls = append(calls, 20)
		return nil
	}, func(err error) {
		if err != nil {
			t.Errorf("second job error = %v", err)
		}
		calls = append(calls, 2)
		callbackCount.Add(1)
	})
	close(firstRelease)
	for callbackCount.Load() < 2 {
		select {
		case result := <-m.jobs.done:
			m.jobs.process(result, func(fn func()) { fn() })
		case <-time.After(time.Second):
			t.Fatal("serial jobs did not finish")
		}
	}
	if !slices.Equal(calls, []int{1, 20, 2}) {
		t.Fatalf("calls = %v, want [1 20 2]", calls)
	}
}

func TestAsyncJobMaxPendingReportsBusy(t *testing.T) {
	m := &Match{MaxPending: 1}
	block := make(chan struct{})
	m.Serial("x").Go(func(context.Context) error { <-block; return nil }, nil)
	got := make(chan error, 1)
	m.Serial("y").Go(func(context.Context) error { return nil }, func(err error) { got <- err })
	select {
	case err := <-got:
		if !errors.Is(err, ErrBusy) {
			t.Fatalf("error = %v, want ErrBusy", err)
		}
	case <-time.After(time.Second):
		t.Fatal("busy callback did not run")
	}
	close(block)
	for m.jobs.pendingCount() > 0 {
		select {
		case result := <-m.jobs.done:
			m.jobs.process(result, func(fn func()) { fn() })
		case <-time.After(time.Second):
			t.Fatal("blocked job did not finish")
		}
	}
}

func TestRunnerWaitsForJobsBeforeOnStop(t *testing.T) {
	var callback, stopped atomic.Bool
	var submitted atomic.Bool
	m := &Match{Rate: 200, PendingTimeout: 50 * time.Millisecond}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m.Update = func(time.Duration) {
		if submitted.CompareAndSwap(false, true) {
			Go(m, func(ctx context.Context) (int, error) {
				<-ctx.Done()
				return 0, ctx.Err()
			}, func(_ int, err error) {
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("callback error = %v, want deadline exceeded", err)
				}
				callback.Store(true)
			})
			cancel()
		}
	}
	m.OnStop = func() {
		if !callback.Load() {
			t.Error("OnStop ran before pending callback")
		}
		stopped.Store(true)
	}
	if err := (&Runner{Matches: []*Match{m}}).Run(ctx); err != nil {
		t.Fatal(err)
	}
	if !stopped.Load() {
		t.Fatal("OnStop did not run")
	}
}
