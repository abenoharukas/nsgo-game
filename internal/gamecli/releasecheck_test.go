package gamecli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

func TestMCPReleaseSelftestFailsAndReportsMissingTool(t *testing.T) {
	saved := documentedMCPTools
	documentedMCPTools = append(slices.Clone(saved), "release_selftest_missing_tool")
	t.Cleanup(func() { documentedMCPTools = saved })
	dir := writeMCPFixture(t)
	out := filepath.Join(t.TempDir(), "release-check.yaml")
	a, stdout, stderr := newTestApp(t)
	if code := run([]string{"mcp", "selftest", "-project", dir, "-output", out}, a); code == 0 {
		t.Fatalf("selftest passed with a missing documented tool (stdout %s, stderr %s)", stdout, stderr)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("a failed selftest wrote no report: %v", err)
	}
	got, err := decodeReleaseCheckReport(data)
	if err != nil {
		t.Fatalf("decode report: %v\n%s", err, data)
	}
	if got.Passed {
		t.Fatalf("report passed with a missing documented tool:\n%s", data)
	}
	i := slices.IndexFunc(got.Checks, func(c releaseCheck) bool { return c.Name == "documented-tools" })
	if i < 0 || got.Checks[i].Status != "fail" || !strings.Contains(got.Checks[i].Error, "release_selftest_missing_tool") {
		t.Fatalf("documented-tools check = %+v, want a failure naming the missing tool\n%s", got.Checks, data)
	}
}
