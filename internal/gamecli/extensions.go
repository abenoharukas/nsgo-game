package gamecli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
)

type extension struct {
	name   string
	source string
	tool   string
	path   string
}

type goModTools struct {
	Tool []struct {
		Path string
	} `json:"Tool"`
}

func extensionName(tool string) string {
	base := filepath.Base(tool)
	base = strings.TrimSuffix(base, ".exe")
	if i := strings.IndexByte(base, '@'); i >= 0 {
		base = base[:i]
	}
	parts := strings.Split(filepath.ToSlash(tool), "/")
	if len(parts) > 1 && isMajorSuffix(base) {
		base = strings.TrimSuffix(parts[len(parts)-2], ".exe")
	}
	if !strings.HasPrefix(base, "game-") || len(base) == len("game-") {
		return ""
	}
	return strings.TrimPrefix(base, "game-")
}

func isMajorSuffix(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	for _, r := range s[1:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func findExtensions() ([]extension, error) {
	cmd := exec.Command("go", "mod", "edit", "-json")
	cmd.Stderr = io.Discard
	out, err := cmd.Output()
	if err != nil && !errors.Is(err, exec.ErrNotFound) {
		out = nil
	}
	var mod goModTools
	if len(out) > 0 {
		if err := json.Unmarshal(out, &mod); err != nil {
			return nil, fmt.Errorf("game: parse go.mod tools: %w", err)
		}
	}
	byName := make(map[string]extension)
	for _, tool := range mod.Tool {
		name := extensionName(tool.Path)
		if name == "" {
			continue
		}
		if old, ok := byName[name]; ok {
			return nil, fmt.Errorf("game: extension %q is provided by both %s and %s", name, old.tool, tool.Path)
		}
		byName[name] = extension{name: name, source: "go tool " + tool.Path, tool: tool.Path}
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasPrefix(name, "game-") {
				continue
			}
			short := extensionName(trimExecutableExt(name))
			if short == "" {
				continue
			}
			if _, exists := byName[short]; exists {
				continue
			}
			path := filepath.Join(dir, name)
			if _, err := exec.LookPath(path); err == nil {
				byName[short] = extension{name: short, source: path, path: path}
			}
		}
	}
	outExt := make([]extension, 0, len(byName))
	for _, ext := range byName {
		outExt = append(outExt, ext)
	}
	sort.Slice(outExt, func(i, k int) bool { return outExt[i].name < outExt[k].name })
	return outExt, nil
}

// trimExecutableExt returns name without the extension that makes it runnable on Windows, one PATHEXT lists such as .exe, .bat or .cmd in any case, so game-bake.CMD is the extension bake there; elsewhere name is returned unchanged, since a Unix executable needs no extension.
func trimExecutableExt(name string) string {
	if runtime.GOOS != "windows" {
		return name
	}
	pathext := os.Getenv("PATHEXT")
	if pathext == "" {
		pathext = ".com;.exe;.bat;.cmd"
	}
	ext := filepath.Ext(name)
	for _, e := range filepath.SplitList(pathext) {
		if e != "" && strings.EqualFold(e, ext) {
			return strings.TrimSuffix(name, ext)
		}
	}
	return name
}

func findExtension(name string) (extension, bool, error) {
	if name == "" || strings.ContainsAny(name, "/\\") {
		return extension{}, false, nil
	}
	exts, err := findExtensions()
	if err != nil {
		return extension{}, false, err
	}
	for _, ext := range exts {
		if ext.name == name {
			return ext, true, nil
		}
	}
	return extension{}, false, nil
}

func extensionProjectDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "game.yaml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func extensionEnv(info func() (*debug.BuildInfo, bool)) []string {
	values := map[string]string{
		"GAME_EXTENSION": "1",
		"GAME_PROJECT":   extensionProjectDir(),
	}
	if info != nil {
		if build, ok := info(); ok && build != nil {
			values["GAME_VERSION"] = build.Main.Version
		}
	}
	seen := make(map[string]bool)
	env := make([]string, 0, len(os.Environ())+len(values))
	for _, item := range os.Environ() {
		name, _, _ := strings.Cut(item, "=")
		if value, replace := values[name]; replace {
			env = append(env, name+"="+value)
			seen[name] = true
			continue
		}
		env = append(env, item)
	}
	for name, value := range values {
		if !seen[name] {
			env = append(env, name+"="+value)
		}
	}
	return env
}

func runExtension(ext extension, args []string, info func() (*debug.BuildInfo, bool), stdout, stderr io.Writer) int {
	var cmd *exec.Cmd
	if ext.tool != "" {
		cmd = exec.Command("go", append([]string{"tool", ext.tool}, args...)...)
	} else {
		cmd = exec.Command(ext.path, args...)
	}
	cmd.Env = extensionEnv(info)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintln(stderr, "game:", err)
		return 1
	}
	return 0
}
