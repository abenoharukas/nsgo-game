package economy

import (
	"sync"
	"testing"
)

func TestWalletIdempotencySpendAndExchange(t *testing.T) {
	w, _ := NewWallet(Config{Version: 1, Currencies: []Currency{{ID: "coins", Cap: 100}, {ID: "gems"}}})
	if _, e := w.Grant("coins", 10, "g"); e != nil {
		t.Fatal(e)
	}
	r, _ := w.Spend("coins", 4, "s")
	r2, _ := w.Spend("coins", 4, "s")
	if r.Balance != r2.Balance || r.Balance != 6 {
		t.Fatal(r, r2)
	}
	if _, _, e := w.Exchange("coins", "gems", 7, 1, "x"); e == nil {
		t.Fatal("overdraw exchange accepted")
	}
}
func TestConcurrentSpendNeverOverdraws(t *testing.T) {
	w, _ := NewWallet(Config{Version: 1, Currencies: []Currency{{ID: "coins"}}})
	w.Grant("coins", 100, "grant")
	var wg sync.WaitGroup
	var mu sync.Mutex
	spent := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if r, e := w.Spend("coins", 10, "s"+string(rune(i))); e == nil {
				mu.Lock()
				spent += -int(r.Amount)
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if spent != 100 {
		t.Fatalf("spent %d", spent)
	}
}
