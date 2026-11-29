package repocheck

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNonGoTreesAreNestedModules(t *testing.T) {
	for _, dir := range []string{"website", "design"} {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
			t.Fatalf("%s must declare a nested module to stay out of the root module zip: %v", dir, err)
		}
	}
}
