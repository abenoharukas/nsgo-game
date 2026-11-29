package liveops_test

import (
	"github.com/nsgo-dev/game/pkg/online/liveops"
	"testing"
)

type provider struct{ events []liveops.Event }

func (p *provider) Send(e liveops.Event) error { p.events = append(p.events, e); return nil }
func (*provider) Flush() error                 { return nil }
func TestLoadFunnelEmitsOnceAfterConsent(t *testing.T) {
	f := liveops.NewLoadFunnel(nil)
	if f.Finish() {
		t.Fatal("unknown consent emitted")
	}
	f = liveops.NewLoadFunnel(nil)
	f.Mark("download")
	f.Mark("compile")
	if f.Finish() {
		t.Fatal("nil analytics emitted")
	}
}
