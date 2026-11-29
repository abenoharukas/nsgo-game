// Command apidiffcheck compares the exported APIs of the module at two
// checkouts. It is intentionally separate from the game module so CI can pin
// the apidiff tool without adding it to the runtime dependency graph.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const modulePath = "github.com/nsgo-dev/game"

type packageStatus struct {
	path   string
	status string
}

func main() {
	base := flag.String("base", "", "base checkout directory")
	head := flag.String("head", ".", "head checkout directory")
	tool := flag.String("apidiff", "apidiff", "apidiff executable")
	out := flag.String("out", "", "report file, or stdout when empty")
	flag.Parse()
	if strings.TrimSpace(*base) == "" {
		fatal(errors.New("-base is required"))
	}
	baseAbs, err := filepath.Abs(*base)
	if err != nil {
		fatal(err)
	}
	headAbs, err := filepath.Abs(*head)
	if err != nil {
		fatal(err)
	}
	if err := validateDirs(baseAbs, headAbs); err != nil {
		fatal(err)
	}
	packages, err := readStability(filepath.Join(headAbs, "docs", "en", "stability.md"))
	if err != nil {
		fatal(err)
	}
	report, breaking, err := compare(packages, baseAbs, headAbs, *tool)
	if err != nil {
		fatal(err)
	}
	if *out == "" {
		fmt.Print(report)
	} else if err := os.WriteFile(*out, []byte(report), 0o644); err != nil {
		fatal(err)
	}
	if breaking {
		os.Exit(2)
	}
}

func validateDirs(base, head string) error {
	if filepath.Clean(base) == filepath.Clean(head) {
		return errors.New("base and head checkouts must be different directories")
	}
	return nil
}

func readStability(file string) ([]packageStatus, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read stability table: %w", err)
	}
	var out []packageStatus
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) < 4 {
			continue
		}
		pkg := strings.Trim(strings.TrimSpace(fields[1]), "`")
		status := strings.TrimSpace(fields[2])
		if pkg == "" || (status != "Stable" && status != "Experimental") {
			continue
		}
		out = append(out, packageStatus{path: pkg, status: strings.ToLower(status)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].path < out[j].path })
	return out, nil
}

func compare(packages []packageStatus, base, head, tool string) (string, bool, error) {
	tmp, err := os.MkdirTemp("", "game-apidiff-")
	if err != nil {
		return "", false, err
	}
	defer os.RemoveAll(tmp)
	var b strings.Builder
	b.WriteString("# Exported API comparison\n\n")
	var incompatible bool
	for _, p := range packages {
		importPath := modulePath
		if p.path != "game" {
			importPath += strings.TrimPrefix(p.path, "game")
		}
		baseFile := filepath.Join(tmp, "base-"+safeName(p.path)+".api")
		headFile := filepath.Join(tmp, "head-"+safeName(p.path)+".api")
		if err := writeExport(tool, base, importPath, baseFile); err != nil {
			if _, statErr := os.Stat(filepath.Join(head, filepath.FromSlash(strings.TrimPrefix(p.path, "game/")))); statErr != nil {
				b.WriteString(fmt.Sprintf("## %s (%s)\n\nPackage removed.\n\n", p.path, p.status))
				if p.status == "stable" || !hasChangelog(head, p.path) {
					incompatible = true
				}
				continue
			}
			return "", false, err
		}
		if err := writeExport(tool, head, importPath, headFile); err != nil {
			return "", false, err
		}
		changes, err := incompatibleChanges(tool, baseFile, headFile)
		if err != nil {
			return "", false, err
		}
		if strings.TrimSpace(changes) == "" {
			continue
		}
		allowed := p.status == "experimental" && hasChangelog(head, p.path)
		if !allowed {
			incompatible = true
		}
		label := "breaking"
		if allowed {
			label = "allowed by changelog"
		}
		b.WriteString(fmt.Sprintf("## %s (%s, %s)\n\n```text\n%s```\n\n", p.path, p.status, label, changes))
	}
	if !incompatible {
		b.WriteString("No incompatible exported API changes.\n")
	}
	return b.String(), incompatible, nil
}

func hasChangelog(root, pkg string) bool {
	paths := []string{filepath.Join(root, "CHANGELOG.md")}
	if entries, err := os.ReadDir(filepath.Join(root, "changelog.d")); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
				paths = append(paths, filepath.Join(root, "changelog.d", entry.Name()))
			}
		}
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), pkg) && (strings.Contains(string(data), "### Changed") || strings.Contains(string(data), "### Removed")) {
			return true
		}
	}
	return false
}

func writeExport(tool, dir, importPath, output string) error {
	cmd := exec.Command(tool, "-w", output, importPath)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if data, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("apidiff export %s in %s: %w\n%s", importPath, dir, err, data)
	}
	return nil
}

func incompatibleChanges(tool, base, head string) (string, error) {
	cmd := exec.Command(tool, "-incompatible", base, head)
	data, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("apidiff compare %s and %s: %w\n%s", base, head, err, data)
	}
	return string(data), nil
}

func safeName(path string) string {
	return strings.NewReplacer("/", "-", "\\", "-", "`", "").Replace(path)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "apidiffcheck:", err)
	os.Exit(1)
}
