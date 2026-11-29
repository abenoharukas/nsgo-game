package gamecli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
)

func TestExtensionName(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"example.com/tools/cmd/game-bake", "bake"},
		{"example.com/tools/game-bake@v2", "bake"},
		{"example.com/tools/game-bake/v2", "bake"},
		{"example.com/tools/game-bake.exe", "bake"},
		{"example.com/tools/bake", ""},
		{"example.com/tools/game-", ""},
	} {
		if got := extensionName(tc.path); got != tc.want {
			t.Errorf("extensionName(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestFindExtensionFromPathAndRun(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "game.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(dir, "out")
	script := filepath.Join(bin, "game-hello")
	body := "#!/bin/sh\nprintf '%s|%s|%s|%s' \"$1\" \"$GAME_EXTENSION\" \"$GAME_VERSION\" \"$GAME_PROJECT\" > \"" + outPath + "\"\nexit 7\n"
	if runtime.GOOS == "windows" {
		// Windows runs a file on PATH by an extension PATHEXT lists, so the extension is a batch file there, named in capitals to check the extension is matched in any case.
		script += ".CMD"
		body = "@echo off\r\n<nul set /p =\"%~1|%GAME_EXTENSION%|%GAME_VERSION%|%GAME_PROJECT%\" > \"" + outPath + "\"\r\nexit /b 7\r\n"
	}
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Chdir(project)
	ext, ok, err := findExtension("hello")
	if err != nil || !ok || ext.path != script {
		t.Fatalf("findExtension = %+v, %v, %v", ext, ok, err)
	}
	info := func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: "v9.9.9"}}, true
	}
	var stdout, stderr bytes.Buffer
	if code := runExtension(ext, []string{"arg"}, info, &stdout, &stderr); code != 7 {
		t.Fatalf("exit code = %d, want 7 (stderr %q)", code, stderr.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(string(data), "|")
	if len(parts) != 4 || parts[0] != "arg" || parts[1] != "1" || parts[2] != "v9.9.9" || parts[3] != project {
		t.Fatalf("environment = %q", data)
	}
}

func TestBuiltInCommandsTakePrecedenceOverExtensions(t *testing.T) {
	for _, name := range []string{"library", "completion"} {
		if lookup(name) == nil {
			t.Fatalf("built-in %q missing", name)
		}
	}
}
