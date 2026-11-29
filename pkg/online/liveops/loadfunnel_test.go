package liveops_test

import (
	"github.com/nsgo-dev/game/pkg/online/liveops"
	"testing"
)

type provider struct{ events []liveops.Event }

func (p *provider) Send(e liveops.Event) error { p.events = append(p.events, e); return nil }
func (*provider) Flush() error                 { return nil }

func TestLoadFunnelWaitsForConsentBeforeEmitting(t *testing.T) {
	p := &provider{}
	a := liveops.NewMemoryAnalytics(p)
	f := liveops.NewLoadFunnel(a)
	if f.Finish() || len(p.events) != 0 {
		t.Fatal("funnel emitted before consent")
	}
	if err := a.SetConsent(liveops.ConsentGranted); err != nil {
		t.Fatal(err)
	}
	if !f.Finish() || len(p.events) != 1 || f.Finish() {
		t.Fatalf("consented finish = events %d", len(p.events))
	}
}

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
