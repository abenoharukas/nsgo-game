package assets

import (
	"errors"
	"testing"

	"github.com/nsgo-dev/game/pkg/project"
)

func TestLayoutDeterministicAndCaps(t *testing.T) {
	d := &project.AssetDelivery{Main: []string{"boot"}, Subpackages: map[string][]string{"chapter": {"level"}}, Remote: []string{"music"}, Caps: &project.AssetCaps{Main: 10, Total: 20}}
	r, err := Layout(d, []Group{{Name: "music", Files: []File{{Path: "music.ogg", Bytes: 30}}}, {Name: "level", Files: []File{{Path: "z.bin", Bytes: 4}, {Path: "a.bin", Bytes: 5}}}, {Name: "boot", Files: []File{{Path: "boot.bin", Bytes: 8}}}})
	var capErr *CapExceededError
	if !errors.As(err, &capErr) || len(r.Violations) != 1 || r.Main.Bytes != 8 || r.Subpackages[0].Files[0].Path != "a.bin" {
		t.Fatalf("report = %+v, err=%v", r, err)
	}
	if r.TotalBytes != 47 {
		t.Fatalf("total = %d, want 47", r.TotalBytes)
	}
}

func TestLayoutUnmentionedGroupsStayInMain(t *testing.T) {
	r, err := Layout(nil, []Group{{Name: "b", Files: []File{{Path: "b", Bytes: 2}}}, {Name: "a", Files: []File{{Path: "a", Bytes: 1}}}})
	if err != nil || r.Main.Name != "main" || r.Main.Bytes != 3 || r.Main.Files[0].Path != "a" {
		t.Fatalf("report = %+v, err=%v", r, err)
	}
}
