package inspect_test

import (
	"github.com/nsgo-dev/game/pkg/online/inspect"
	"net/http"
	"net/http/httptest"
	"testing"
)

type p struct{}

func (p) Matches() []inspect.Match { return []inspect.Match{{Name: "m"}} }
func (p) Rooms() []inspect.Room    { return []inspect.Room{{ID: 1}} }
func (p) Peers() []inspect.Peer    { return []inspect.Peer{{ID: 2}} }
func TestHandlerAuthAndPprofOptIn(t *testing.T) {
	h := inspect.NewHandler(inspect.Config{Provider: p{}, Authorize: func(r *http.Request) bool { return r.Header.Get("X-Admin") == "yes" }})
	r := httptest.NewRequest("GET", "/admin/v1/matches", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("code=%d", w.Code)
	}
	r.Header.Set("X-Admin", "yes")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("code=%d", w.Code)
	}
	r = httptest.NewRequest("GET", "/debug/pprof/", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 404 {
		t.Fatalf("pprof code=%d", w.Code)
	}
}
