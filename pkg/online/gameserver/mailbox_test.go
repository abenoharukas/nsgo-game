package gameserver

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// startRunner runs r in the background and returns a function that stops it and waits for Run to return.
func startRunner(t *testing.T, r *Runner) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		if err := r.Run(ctx); err != nil {
			t.Errorf("Run = %v", err)
		}
	}()
	return func() {
		cancel()
		<-runDone
	}
}

func TestMatchMailboxCapacity(t *testing.T) {
	m := &Match{Mailbox: 2}
	if err := m.Post(func() {}); err != nil {
		t.Fatal(err)
	}
	if err := m.Post(func() {}); err != nil {
		t.Fatal(err)
	}
	if err := m.Post(func() {}); !errors.Is(err, ErrMailboxFull) {
		t.Fatalf("third Post = %v, want ErrMailboxFull", err)
	}
	if err := m.Call(context.Background(), func() error { return nil }); !errors.Is(err, ErrMailboxFull) {
		t.Fatalf("Call on a full mailbox = %v, want ErrMailboxFull", err)
	}
	if got := m.MailboxLen(); got != 2 {
		t.Fatalf("MailboxLen = %d, want 2", got)
	}
}

func TestMatchMailboxRunsInOrderBeforeUpdate(t *testing.T) {
	var got []int
	firstTick := make(chan []int, 1)
	var ticks atomic.Int64
	m := &Match{Rate: 1000, Update: func(time.Duration) {
		if ticks.Add(1) == 1 {
			firstTick <- append([]int(nil), got...)
		}
	}}
	for i := range 10 {
		if err := m.Post(func() { got = append(got, i) }); err != nil {
			t.Fatal(err)
		}
	}
	stop := startRunner(t, &Runner{Matches: []*Match{m}})
	defer stop()
	order := <-firstTick
	if len(order) != 10 {
		t.Fatalf("callbacks run before the first Update = %d, want 10", len(order))
	}
	for i, v := range order {
		if v != i {
			t.Fatalf("callback order = %v, want 0..9", order)
		}
	}
}

func TestMatchMailboxBudgetPerTick(t *testing.T) {
	const posted = mailboxBudget + 36
	var ran int
	perTick := make(chan int, 2)
	var ticks atomic.Int64
	m := &Match{Rate: 1000, Update: func(time.Duration) {
		if n := ticks.Add(1); n <= 2 {
			perTick <- ran
		}
	}}
	for range posted {
		if err := m.Post(func() { ran++ }); err != nil {
			t.Fatal(err)
		}
	}
	stop := startRunner(t, &Runner{Matches: []*Match{m}})
	defer stop()
	if got := <-perTick; got != mailboxBudget {
		t.Fatalf("callbacks run before tick 1 = %d, want %d", got, mailboxBudget)
	}
	if got := <-perTick; got != posted {
		t.Fatalf("callbacks run before tick 2 = %d, want %d", got, posted)
	}
}

// TestMatchCallFromManyGoroutines relies on -race: callbacks and Update share unguarded state, which is only safe because the runner runs them all on one goroutine.
func TestMatchCallFromManyGoroutines(t *testing.T) {
	const workers, calls = 8, 50
	var counter, ticks int
	m := &Match{Rate: 1000, Mailbox: 16, Update: func(time.Duration) { ticks++ }}
	stop := startRunner(t, &Runner{Matches: []*Match{m}})
	defer stop()
	var posted atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range calls {
				if err := m.Call(context.Background(), func() error { counter++; _ = ticks; return nil }); err != nil {
					t.Errorf("Call = %v", err)
					return
				}
				for {
					err := m.Post(func() { counter++; _ = ticks })
					if err == nil {
						posted.Add(1)
						break
					}
					if !errors.Is(err, ErrMailboxFull) {
						t.Errorf("Post = %v", err)
						return
					}
					time.Sleep(time.Millisecond)
				}
			}
		})
	}
	wg.Wait()
	var seen int
	if err := m.Call(context.Background(), func() error { seen = counter; return nil }); err != nil {
		t.Fatal(err)
	}
	if want := workers*calls + int(posted.Load()); seen != want {
		t.Fatalf("counter = %d, want %d", seen, want)
	}
}

func TestMatchCallReturnsResult(t *testing.T) {
	m := &Match{Rate: 1000, Update: func(time.Duration) {}}
	stop := startRunner(t, &Runner{Matches: []*Match{m}})
	defer stop()
	want := errors.New("rejected")
	if err := m.Call(context.Background(), func() error { return want }); !errors.Is(err, want) {
		t.Fatalf("Call = %v, want %v", err, want)
	}
}

func TestMatchCallHonorsContext(t *testing.T) {
	m := &Match{}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := m.Call(ctx, func() error { return nil }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Call on a match that never runs = %v, want DeadlineExceeded", err)
	}
}

func TestMatchStopReleasesPendingCallAndRejectsWork(t *testing.T) {
	m := &Match{Rate: 1, Update: func(time.Duration) {}}
	stop := startRunner(t, &Runner{Matches: []*Match{m}})
	called := make(chan error, 1)
	go func() { called <- m.Call(context.Background(), func() error { return nil }) }()
	deadline := time.Now().Add(5 * time.Second)
	for m.MailboxLen() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("Call never queued")
		}
		time.Sleep(time.Millisecond)
	}
	stop()
	select {
	case err := <-called:
		if !errors.Is(err, ErrMatchStopped) {
			t.Fatalf("pending Call = %v, want ErrMatchStopped", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("pending Call still blocked after the match stopped")
	}
	if got := m.MailboxLen(); got != 0 {
		t.Fatalf("MailboxLen after stop = %d, want 0", got)
	}
	if err := m.Post(func() {}); !errors.Is(err, ErrMatchStopped) {
		t.Fatalf("Post after stop = %v, want ErrMatchStopped", err)
	}
	if err := m.Call(context.Background(), func() error { return nil }); !errors.Is(err, ErrMatchStopped) {
		t.Fatalf("Call after stop = %v, want ErrMatchStopped", err)
	}
}

func TestMatchMailboxPanicFollowsOnPanic(t *testing.T) {
	var mu sync.Mutex
	var panics []Panic
	var updates atomic.Int64
	updatesAtPanic := make(chan int64, 1)
	m := &Match{Rate: 1000, Update: func(time.Duration) { updates.Add(1) }}
	stop := startRunner(t, &Runner{Matches: []*Match{m}, OnPanic: func(p Panic) PanicAction {
		mu.Lock()
		panics = append(panics, p)
		mu.Unlock()
		updatesAtPanic <- updates.Load()
		return StopMatch
	}})
	defer stop()
	err := m.Call(context.Background(), func() error { panic("boom") })
	if !errors.Is(err, ErrMatchStopped) {
		t.Fatalf("Call whose callback panicked = %v, want ErrMatchStopped", err)
	}
	atPanic := <-updatesAtPanic
	deadline := time.Now().Add(5 * time.Second)
	for !errors.Is(m.Post(func() {}), ErrMatchStopped) {
		if time.Now().After(deadline) {
			t.Fatal("match still accepts work after a callback panic")
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(10 * time.Millisecond)
	if got := updates.Load(); got != atPanic {
		t.Fatalf("Update ran %d more times after the callback panic", got-atPanic)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(panics) != 1 || panics[0].Value != "boom" || panics[0].Match != m || panics[0].Tick == 0 {
		t.Fatalf("OnPanic calls = %+v, want one boom panic on the match with a tick", panics)
	}
}
