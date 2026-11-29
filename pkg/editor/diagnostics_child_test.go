package editor

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func newChildLogTestEditor(t *testing.T) *Editor {
	t.Helper()
	ed := &Editor{DiagnosticsLogDir: t.TempDir()}
	ed.AgentSecretStore = NewMemorySecretStore(map[string]string{AgentAPIKeySecretAccount: "stored-agent-key-0123456789"})
	return ed
}

func TestChildLogWriterRedactsStream(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || len(home) < 2 {
		t.Skip("no home directory to redact")
	}
	const storedKey = "stored-agent-key-0123456789"
	const token = "eyJhbGciOiJIUzI1NiJ9.payload.signature"
	ed := newChildLogTestEditor(t)

	var ui []string
	w := ed.childOutputStreamWriter(ChildLogAssetBuild, func(line string) { ui = append(ui, line) })
	child := fmt.Sprintf("reading %s/project/game.yaml\nBearer %s\nkey %s rejected\n", home, token, storedKey)
	if _, err := io.WriteString(w, child); err != nil {
		t.Fatal(err)
	}
	w.Flush()

	if got := strings.Join(ui, "|"); !strings.Contains(got, "game.yaml") {
		t.Fatalf("the output panel lost the line: %q", got)
	}
	ed.closeChildLogs()
	data, err := os.ReadFile(ed.DiagnosticsLogDir + "/asset-build.log")
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{home, token, storedKey} {
		if strings.Contains(string(data), leak) {
			t.Fatalf("stream leaks %q:\n%s", leak, data)
		}
	}
	if !strings.Contains(string(data), "game.yaml") {
		t.Fatalf("stream lost the line:\n%s", data)
	}
}

func TestChildLogWriterSharesAndCloses(t *testing.T) {
	ed := newChildLogTestEditor(t)
	first := ed.childLogWriter(ChildLogAgent)
	if again := ed.childLogWriter(ChildLogAgent); again != first {
		t.Fatal("two writers for one stream would race on rotation")
	}
	if other := ed.childLogWriter(ChildLogExport); other == first {
		t.Fatal("different streams must not share a writer")
	}
	ed.closeChildLogs()
	if len(ed.childLogs) != 0 {
		t.Fatalf("closeChildLogs left %d streams open", len(ed.childLogs))
	}
	if again := ed.childLogWriter(ChildLogAgent); again == first {
		t.Fatal("a closed stream must not be reused")
	}
	ed.closeChildLogs()
}

func TestChildTeeWritesThroughWithoutLog(t *testing.T) {
	ed := &Editor{DiagnosticsLogDir: "/nonexistent-diagnostics-dir-for-tee-test"}
	var buf bytes.Buffer
	if got := ed.childTee(ChildLogExport, &buf); got == nil {
		t.Fatal("childTee returned a nil writer")
	}
}
