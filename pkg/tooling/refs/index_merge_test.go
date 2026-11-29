package refs_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/game/pkg/tooling/refs"
)

const mergeUIDA = "abcdefghjkmnp"
const mergeUIDB = "bcdefghjkmnpq"

func TestMergeIndexJoinsIndependentAddsAndEdits(t *testing.T) {
	base := &refs.Index{Version: 1, Files: []refs.IndexEntry{{Path: "a.scene.yaml", UID: mergeUIDA}}}
	ours := &refs.Index{Version: 1, Files: []refs.IndexEntry{{Path: "a.scene.yaml", UID: mergeUIDA}, {Path: "b.yaml", SHA256: strings.Repeat("1", 64)}}}
	theirs := &refs.Index{Version: 1, Files: []refs.IndexEntry{{Path: "a.scene.yaml", UID: mergeUIDA}, {Path: "c.yaml", SHA256: strings.Repeat("2", 64)}}}
	got, conflicts, err := refs.MergeIndex(base, ours, theirs)
	if err != nil || len(conflicts) != 0 {
		t.Fatalf("MergeIndex = %#v, %v, %v", got, conflicts, err)
	}
	if len(got.Files) != 3 || got.Files[1].Path != "b.yaml" || got.Files[2].Path != "c.yaml" {
		t.Fatalf("merged files = %#v, want sorted union", got.Files)
	}
}

func TestMergeIndexReportsSamePathConflictAndKeepsOurs(t *testing.T) {
	base := &refs.Index{Version: 1, Files: []refs.IndexEntry{{Path: "a.yaml", SHA256: strings.Repeat("0", 64)}}}
	ours := &refs.Index{Version: 1, Files: []refs.IndexEntry{{Path: "a.yaml", SHA256: strings.Repeat("1", 64)}}}
	theirs := &refs.Index{Version: 1, Files: []refs.IndexEntry{{Path: "a.yaml", SHA256: strings.Repeat("2", 64)}}}
	got, conflicts, err := refs.MergeIndex(base, ours, theirs)
	if err != nil || len(conflicts) != 1 || conflicts[0].Path != "a.yaml" {
		t.Fatalf("MergeIndex = %#v, %v, %v", got, conflicts, err)
	}
	if got.Files[0].SHA256 != strings.Repeat("1", 64) {
		t.Fatalf("conflicted value = %#v, want ours", got.Files[0])
	}
}

func TestMergeIndexRejectsInvalidInput(t *testing.T) {
	_, _, err := refs.MergeIndex(&refs.Index{Version: 1}, &refs.Index{Version: 2}, &refs.Index{Version: 1})
	if err == nil || !strings.Contains(err.Error(), "unsupported index version") {
		t.Fatalf("error = %v, want unsupported index version", err)
	}
}
