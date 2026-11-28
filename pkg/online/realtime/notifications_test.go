package realtime

import "testing"
import "encoding/json"

func TestPersistentOfflineAndOnlineDelivery(t *testing.T) {
	s := NewStore()
	s.SetOnline("a", false)
	n, err := s.Notify(Notification{To: "a", Code: "gift", Persistent: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.History("a", 0, 10)) != 1 {
		t.Fatal("missing")
	}
	s.SetOnline("a", true)
	ch, stop := s.Subscribe("a", 1)
	defer stop()
	_, _ = s.Notify(Notification{To: "a", Code: "ping"})
	select {
	case got := <-ch:
		if got.Code != "ping" {
			t.Fatal(got.Code)
		}
	default:
		t.Fatal("not delivered")
	}
	_ = n
}

func TestNonPersistentOfflineIsDroppedAndHistoryCursorDeletes(t *testing.T) {
	s := NewStore()
	s.SetOnline("a", false)
	if _, err := s.Notify(Notification{To: "a", Code: "ping"}); err != nil {
		t.Fatal(err)
	}
	n, err := s.Notify(Notification{To: "a", Code: "gift", Persistent: true, Content: []byte(`{"coins":1}`)})
	if err != nil {
		t.Fatal(err)
	}
	if got := s.History("a", n.ID, 10); len(got) != 0 {
		t.Fatalf("history before cursor = %+v, want empty", got)
	}
	rows := s.History("a", 0, 10)
	if len(rows) != 1 || rows[0].Code != "gift" {
		t.Fatalf("history = %+v", rows)
	}
	if err := s.Delete("a", n.ID); err != nil {
		t.Fatal(err)
	}
	if len(s.History("a", 0, 10)) != 0 {
		t.Fatal("deleted notification remained in history")
	}
}

func TestSubscribeStopIsIdempotentAndContentIsCopied(t *testing.T) {
	s := NewStore()
	s.SetOnline("a", true)
	ch, stop := s.Subscribe("a", 1)
	stop()
	stop()
	payload := json.RawMessage(`{"x":1}`)
	if _, err := s.Notify(Notification{To: "a", Code: "x", Content: payload}); err != nil {
		t.Fatal(err)
	}
	if string(payload) != `{"x":1}` {
		t.Fatal("notification mutated caller content")
	}
	_ = ch
}
