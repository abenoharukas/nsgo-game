package gamecli

import (
	"encoding/json"
	"runtime/debug"
	"strings"
	"testing"
)

func testBuildInfo() *debug.BuildInfo {
	return &debug.BuildInfo{
		Path:      "github.com/nsgo-dev/game/cmd/game",
		GoVersion: "go1.27.3",
		Main:      debug.Module{Path: gameModule, Version: "v0.4.0"},
		Deps:      []*debug.Module{{Path: "github.com/nsgo-dev/nsgo", Version: "v0.3.4"}},
		Settings:  []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef"}, {Key: "vcs.modified", Value: "true"}},
	}
}

func TestVersionCommandTextAndAlias(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"-version"}} {
		a, stdout, stderr := newTestApp(t)
		a.readBuildInfo = func() (*debug.BuildInfo, bool) { return testBuildInfo(), true }
		if code := run(args, a); code != 0 {
			t.Fatalf("%v exit %d, stderr %q", args, code, stderr.String())
		}
		got := stdout.String()
		for _, want := range []string{"game v0.4.0 (github.com/nsgo-dev/game) revision 0123456789abcdef +dirty", "nsgo v0.3.4 (github.com/nsgo-dev/nsgo) revision 0123456789abcdef +dirty", "go go1.27.3"} {
			if !strings.Contains(got, want) {
				t.Errorf("%v output %q does not contain %q", args, got, want)
			}
		}
	}
}

func TestVersionCommandJSON(t *testing.T) {
	a, stdout, stderr := newTestApp(t)
	a.readBuildInfo = func() (*debug.BuildInfo, bool) { return testBuildInfo(), true }
	if code := run([]string{"version", "-json"}, a); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	var got versionReport
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Modules) != 2 || got.Modules[0].Version != "v0.4.0" || got.Modules[1].Name != "nsgo" || !got.Modules[1].Dirty {
		t.Fatalf("report = %+v", got)
	}
}

func TestVersionReportForMissingBuildInfo(t *testing.T) {
	got := makeVersionReport(nil)
	if len(got.Modules) != 0 || got.Go == "" || got.OS == "" || got.Arch == "" {
		t.Fatalf("report = %+v", got)
	}
}

func TestVersionReportForReplacedModules(t *testing.T) {
	info := testBuildInfo()
	info.Main.Version = ""
	info.Main.Replace = &debug.Module{Path: "/checkout/game"}
	info.Deps[0].Version = ""
	info.Deps[0].Replace = &debug.Module{Path: "/checkout/nsgo"}
	got := makeVersionReport(info)
	if got.Modules[0].Version != "(devel)" || got.Modules[1].Version != "(devel)" {
		t.Fatalf("report = %+v", got)
	}
}
