package gamecli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestMCPReleaseSelftestWritesStrictDeterministicReport(t *testing.T) {
	mcpEndpoints(t)
	dir := writeMCPFixture(t)
	out := filepath.Join(t.TempDir(), "release-check.yaml")
	a, stdout, stderr := newTestApp(t)
	if code := run([]string{"mcp", "selftest", "-project", dir, "-output", out}, a); code != 0 {
		t.Fatalf("selftest exit %d (stdout %s, stderr %s)", code, stdout, stderr)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var got releaseCheckReport
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("decode report: %v\n%s", err, data)
	}
	if got.Version != releaseCheckVersion || !got.Passed || len(got.Checks) == 0 {
		t.Fatalf("report = %+v", got)
	}
	encoded, err := yaml.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, encoded) {
		t.Fatalf("report is not deterministic:\n%s\nencoded:\n%s", data, encoded)
	}
	if _, err := decodeReleaseCheckReport([]byte("version: 1\nunknown: true\n")); err == nil {
		t.Fatal("unknown report field decoded successfully")
	}
}
