package gamecli

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestDevDebugForwardsToNSGoDevAndAnnouncesTheAttachConfig(t *testing.T) {
	runs := stubDev(t, nil)
	dir := newProject(t, "native", "resources")

	a, _, stderr := newTestApp(t)
	if code := run([]string{"dev", "-debug", dir}, a); code != 0 {
		t.Fatalf("exit %d (stderr: %s)", code, stderr)
	}
	if len(*runs) != 1 {
		t.Fatalf("%d runs, want 1", len(*runs))
	}
	got := (*runs)[0]
	if want := []string{"tool", "nsgo", "dev", "-debug", dir}; !slices.Equal(got.args, want) {
		t.Fatalf("args = %q, want %q", got.args, want)
	}
	// The stderr nsgo dev writes to is wrapped so Delve's listen line can be announced.
	if got.stderr == a.stderr {
		t.Fatal("debug runs wrap stderr to watch for Delve's listen announcement")
	}
}

func TestDevDebugRefusesNonNativeTargets(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string // nsgo.yaml dev.target
		args   []string
		want   string
	}{
		{"web from nsgo.yaml", "web", nil, "-debug runs the native target under Delve, not the web target"},
		{"web passed through", "native", []string{"-target", "web"}, "-debug runs the native target under Delve, not the web target"},
		{"tui", "tui", nil, "-debug runs the native target under Delve, not the tui target"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runs := stubDev(t, nil)
			dir := newProject(t, tc.target, "resources")

			a, _, _ := newTestApp(t)
			args := append([]string{"dev", "-debug", dir}, tc.args...)
			if code := run(args, a); code == 0 {
				t.Fatalf("exit 0, want refusal (runs: %d)", len(*runs))
			}
			if len(*runs) != 0 {
				t.Fatalf("nsgo dev started %d times, want 0", len(*runs))
			}
		})
	}

	// The error message reaches stderr.
	runs := stubDev(t, nil)
	dir := newProject(t, "web", "resources")
	a, _, stderr := newTestApp(t)
	if code := run([]string{"dev", "-debug", dir}, a); code == 0 {
		t.Fatal("exit 0, want refusal")
	}
	if !strings.Contains(stderr.String(), "-debug runs the native target under Delve, not the web target") {
		t.Fatalf("stderr = %q", stderr)
	}
	if len(*runs) != 0 {
		t.Fatalf("nsgo dev started %d times, want 0", len(*runs))
	}
}

func TestDevDebugNativeTargetIsAccepted(t *testing.T) {
	runs := stubDev(t, nil)
	dir := newProject(t, "native", "resources")

	a, _, _ := newTestApp(t)
	if code := run([]string{"dev", "-debug", dir}, a); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if len(*runs) != 1 {
		t.Fatalf("%d runs, want 1", len(*runs))
	}
}

func TestDelveAttachWriterAnnouncesEachListenLine(t *testing.T) {
	var out bytes.Buffer
	w := newDelveAttachWriter(&out)

	if _, err := w.Write([]byte("game dev: reloading assets from /tmp/game/resources\nAPI server listening at: 127.0.0.1:40000\n")); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.Contains(text, "API server listening at: 127.0.0.1:40000") {
		t.Fatalf("the Delve line did not pass through:\n%s", text)
	}
	if !strings.Contains(text, "Delve is listening at 127.0.0.1:40000") {
		t.Fatalf("no attach announcement:\n%s", text)
	}
	for _, want := range []string{`"name": "Attach to game"`, `"debugAdapter": "dlv-dap"`, `"port": 40000`} {
		if !strings.Contains(text, want) {
			t.Fatalf("announcement missing %s:\n%s", want, text)
		}
	}

	// A line split across writes announces once it completes, and each rebuild's new line announces again.
	if _, err := w.Write([]byte("API server listening at: 127.0.0.1:400")); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), "Delve is listening") != 1 {
		t.Fatalf("partial line announced early:\n%s", out.String())
	}
	if _, err := w.Write([]byte("01\n")); err != nil {
		t.Fatal(err)
	}
	text = out.String()
	if strings.Count(text, "Delve is listening") != 2 {
		t.Fatalf("rebuild announcement missing:\n%s", text)
	}
	if !strings.Contains(text, "Delve is listening at 127.0.0.1:40001") {
		t.Fatalf("second address missing:\n%s", text)
	}
}
