package repocheck_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

var requiredExamplePackages = []string{
	"pkg/ability", "pkg/animclip", "pkg/cards", "pkg/fighting", "pkg/fog", "pkg/framedata",
	"pkg/jsonschema", "pkg/loaderr", "pkg/loot", "pkg/online/cloudsave", "pkg/online/cloudsave/sqlstore",
	"pkg/online/cloudsave/storetest", "pkg/online/leaderboard/selfhost", "pkg/platformer", "pkg/procgen",
	"pkg/quality", "pkg/quest", "pkg/rts", "pkg/statedump", "pkg/stats", "pkg/tooling/assetcheck",
	"pkg/tooling/bench", "pkg/vehicle3d", "pkg/vn", "pkg/worldmap",
}

func TestRequiredPackagesHaveExamples(t *testing.T) {
	for _, dir := range requiredExamplePackages {
		matches, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, filename := range matches {
			f, err := parser.ParseFile(token.NewFileSet(), filename, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Example") {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s has no Example function", dir)
		}
	}
}
