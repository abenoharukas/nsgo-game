// Package economy provides a concurrency-safe, idempotent wallet core for a server-owned economy service.
package economy

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrInsufficient    = errors.New("economy: insufficient balance")
	ErrCapExceeded     = errors.New("economy: balance cap exceeded")
	ErrUnknownCurrency = errors.New("economy: unknown currency")
	ErrDuplicateKey    = errors.New("economy: idempotency key already used")
)

type Currency struct {
	ID  string `yaml:"id"`
	Cap int64  `yaml:"cap,omitempty"`
}
type Config struct {
	Version    int        `yaml:"version"`
	Currencies []Currency `yaml:"currencies"`
}

func (c Config) Validate() error {
	if c.Version != 1 {
		return fmt.Errorf("economy: unsupported config version %d", c.Version)
	}
	seen := map[string]bool{}
	for _, cur := range c.Currencies {
		if cur.ID == "" || seen[cur.ID] || cur.Cap < 0 {
			return fmt.Errorf("economy: invalid currency %q", cur.ID)
		}
		seen[cur.ID] = true
	}
	return nil
}

type Wallet struct {
	mu       sync.Mutex
	caps     map[string]int64
	balances map[string]int64
	keys     map[string]Result
}
type Result struct {
	Currency string
	Amount   int64
	Balance  int64
}

func NewWallet(c Config) (*Wallet, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	w := &Wallet{caps: map[string]int64{}, balances: map[string]int64{}, keys: map[string]Result{}}
	for _, cur := range c.Currencies {
		w.caps[cur.ID] = cur.Cap
	}
	return w, nil
}
func (w *Wallet) Balance(currency string) (int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.caps[currency]; !ok {
		return 0, ErrUnknownCurrency
	}
	return w.balances[currency], nil
}
func (w *Wallet) Grant(currency string, amount int64, key string) (Result, error) {
	return w.apply(currency, amount, key, false)
}
func (w *Wallet) Spend(currency string, amount int64, key string) (Result, error) {
	return w.apply(currency, -amount, key, true)
}
func (w *Wallet) apply(currency string, delta int64, key string, spending bool) (Result, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.caps[currency]; !ok {
		return Result{}, ErrUnknownCurrency
	}
	if amountInvalid(delta, key) {
		return Result{}, errors.New("economy: invalid amount or idempotency key")
	}
	if prior, ok := w.keys[key]; ok {
		return prior, nil
	}
	old := w.balances[currency]
	next := old + delta
	if spending && next < 0 {
		return Result{}, ErrInsufficient
	}
	if !spending && w.caps[currency] > 0 && next > w.caps[currency] {
		return Result{}, ErrCapExceeded
	}
	r := Result{Currency: currency, Amount: delta, Balance: next}
	w.balances[currency] = next
	w.keys[key] = r
	return r, nil
}
func amountInvalid(delta int64, key string) bool { return delta == 0 || key == "" }
func (w *Wallet) Exchange(from, to string, amount, receive int64, key string) (Result, Result, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if amount <= 0 || receive <= 0 || key == "" {
		return Result{}, Result{}, errors.New("economy: invalid exchange")
	}
	if _, ok := w.caps[from]; !ok {
		return Result{}, Result{}, ErrUnknownCurrency
	}
	if _, ok := w.caps[to]; !ok {
		return Result{}, Result{}, ErrUnknownCurrency
	}
	if prior, ok := w.keys[key]; ok {
		return prior, Result{Currency: to, Balance: w.balances[to]}, nil
	}
	if w.balances[from] < amount {
		return Result{}, Result{}, ErrInsufficient
	}
	next := w.balances[to] + receive
	if w.caps[to] > 0 && next > w.caps[to] {
		return Result{}, Result{}, ErrCapExceeded
	}
	sp := Result{Currency: from, Amount: -amount, Balance: w.balances[from] - amount}
	gr := Result{Currency: to, Amount: receive, Balance: next}
	w.balances[from] = sp.Balance
	w.balances[to] = gr.Balance
	w.keys[key] = sp
	return sp, gr, nil
}
