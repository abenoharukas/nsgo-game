package spawn

import (
	"github.com/nsgo-dev/game/pkg/random"
	"testing"
)

func doc() *Document {
	return &Document{Version: 1, MaxLive: 4, Waves: []Wave{{At: 0, Groups: []Group{{Enemy: "bat", Count: 3, Interval: .5, RingRadius: 2}}}}}
}
func TestDirectorDeterministicAndCapped(t *testing.T) {
	a, b := NewDirector(doc(), random.New(4)), NewDirector(doc(), random.New(4))
	x := a.Step(1, Rect{Min: Vec2{-1, -1}, Max: Vec2{1, 1}}, Vec2{})
	y := b.Step(.5, Rect{Min: Vec2{-1, -1}, Max: Vec2{1, 1}}, Vec2{})
	y = append(y, b.Step(.5, Rect{Min: Vec2{-1, -1}, Max: Vec2{1, 1}}, Vec2{})...)
	if len(x) != len(y) {
		t.Fatalf("events %d %d", len(x), len(y))
	}
	if len(x) > 4 {
		t.Fatal("cap exceeded")
	}
}
func TestRoundTrip(t *testing.T) {
	d := doc()
	raw, e := d.Encode()
	if e != nil {
		t.Fatal(e)
	}
	got, e := Parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	again, _ := got.Encode()
	if string(raw) != string(again) {
		t.Fatalf("not canonical\n%s\n%s", raw, again)
	}
}

func TestDirectorSortsWavesByTime(t *testing.T) {
	d := &Document{Version: 1, MaxLive: 2, Waves: []Wave{{At: 2, Groups: []Group{{Enemy: "late", Count: 1}}}, {At: 0, Groups: []Group{{Enemy: "early", Count: 1}}}}}
	got := NewDirector(d, random.New(1)).Step(0.1, Rect{}, Vec2{})
	if len(got) != 1 || got[0].Enemy != "early" {
		t.Fatalf("events = %#v", got)
	}
}
