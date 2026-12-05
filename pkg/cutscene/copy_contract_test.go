package cutscene

import (
 "strings"
 "testing"
)

func TestCopyTrackContract(t *testing.T) {
 raw := "version: 2\nkind: timeline\nlength: 2s\ntracks:\n- kind: copy\n  target: lamp\n  clips:\n  - start: 0s\n    duration: 1s\n    target: cart\n    location: xz\n    mix: replace\n"
 c, err := Parse([]byte(raw)); if err != nil { t.Fatal(err) }
 if c.Tracks[0].Kind != TrackCopy || c.Tracks[0].Clips[0].Location != "xz" { t.Fatalf("copy fields not parsed: %#v", c.Tracks[0]) }
 _, err = Parse([]byte(strings.Replace(raw, "    location: xz\n", "", 1))); if err == nil || !strings.Contains(err.Error(), "channel") { t.Fatalf("expected channel error, got %v", err) }
}
