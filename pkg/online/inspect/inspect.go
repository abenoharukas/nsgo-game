// Package inspect provides an authenticated, read-only admin inspection HTTP contract.
package inspect

import (
	"encoding/json"
	"net/http"
	"net/http/pprof"
	"runtime"
	"time"
)

type Match struct {
	Name     string `json:"name"`
	Rate     int    `json:"rate"`
	Ticks    uint64 `json:"ticks"`
	Overruns uint64 `json:"overruns"`
}
type Room struct {
	ID      uint64    `json:"id"`
	State   string    `json:"state"`
	Members int       `json:"members"`
	Created time.Time `json:"created"`
}
type Peer struct {
	ID    uint64 `json:"id"`
	Room  uint64 `json:"room"`
	Inbox int    `json:"inbox"`
}
type Runtime struct {
	Goroutines int    `json:"goroutines"`
	HeapBytes  uint64 `json:"heap_bytes"`
	NumGC      uint32 `json:"num_gc"`
}
type Provider interface {
	Matches() []Match
	Rooms() []Room
	Peers() []Peer
}
type Config struct {
	Authorize   func(*http.Request) bool
	Provider    Provider
	EnablePprof bool
}

func NewHandler(c Config) http.Handler {
	m := http.NewServeMux()
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c.Authorize != nil && !c.Authorize(r) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	write := func(v any) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(v)
		})
	}
	if c.Provider != nil {
		m.Handle("/admin/v1/matches", auth(write(c.Provider.Matches())))
		m.Handle("/admin/v1/rooms", auth(write(c.Provider.Rooms())))
		m.Handle("/admin/v1/peers", auth(write(c.Provider.Peers())))
	}
	m.Handle("/admin/v1/runtime", auth(write(func() Runtime {
		var s runtime.MemStats
		runtime.ReadMemStats(&s)
		return Runtime{Goroutines: runtime.NumGoroutine(), HeapBytes: s.HeapAlloc, NumGC: s.NumGC}
	}())))
	if c.EnablePprof {
		m.Handle("/debug/pprof/", auth(http.HandlerFunc(pprof.Index)))
		m.Handle("/debug/pprof/cmdline", auth(http.HandlerFunc(pprof.Cmdline)))
		m.Handle("/debug/pprof/profile", auth(http.HandlerFunc(pprof.Profile)))
	}
	return m
}
