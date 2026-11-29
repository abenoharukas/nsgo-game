package repocheck

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTemplatesCarryAgentGuides(t *testing.T) {
	rootGuide, err := os.ReadFile(filepath.Join("template", "template", "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	wantClaude := "@AGENTS.md\n"
	matches, err := filepath.Glob("template/*/template")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatal("no templates found")
	}
	for _, dir := range matches {
		for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Errorf("%s: %v", filepath.Join(dir, name), err)
				continue
			}
			if len(data) == 0 {
				t.Errorf("%s is empty", filepath.Join(dir, name))
			}
			if name == "AGENTS.md" && string(data) != string(rootGuide) {
				t.Errorf("%s differs from template/template/AGENTS.md", filepath.Join(dir, name))
			}
			if name == "CLAUDE.md" && string(data) != wantClaude {
				t.Errorf("%s must contain exactly %q", filepath.Join(dir, name), wantClaude)
			}
		}
	}

	internalMatches, err := filepath.Glob("internal/gamecli/_templates/projects/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range internalMatches {
		for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Errorf("%s: %v", filepath.Join(dir, name), err)
				continue
			}
			want := string(rootGuide)
			if name == "CLAUDE.md" {
				want = wantClaude
			}
			if string(data) != want {
				t.Errorf("%s differs from the canonical template guide", filepath.Join(dir, name))
			}
		}
	}
}
