package agentdir

import (
	"context"
	"testing"
	"time"
)

func TestCacheRoundTripAndModelValidation(t *testing.T) {
	c := Cache{Version: 1, Agents: []Info{{Name: "codex", Path: "/bin/codex", SignIn: Unknown, Checked: time.Unix(1, 0)}}}
	b, e := EncodeCache(c)
	if e != nil {
		t.Fatal(e)
	}
	got, e := DecodeCache(b)
	if e != nil || len(got.Agents) != 1 {
		t.Fatalf("%+v %v", got, e)
	}
	if ValidateModelID("bad model") == nil {
		t.Fatal("accepted unsafe id")
	}
}
func TestProbeVersion(t *testing.T) {
	i, e := Probe(context.Background(), "sh", "/bin/false")
	if e == nil || i.SignIn != Unknown {
		t.Fatal("expected --version failure")
	}
}
