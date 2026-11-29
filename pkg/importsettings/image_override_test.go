package importsettings_test

import (
	"github.com/nsgo-dev/game/pkg/importsettings"
	"testing"
)

func TestImageTargetOverrides(t *testing.T) {
	d := []byte("version: 1\nimage:\n  format: rgba8\n  maxSize: 1024\n  targets:\n    ios: {format: astc4x4, maxSize: 512}\n")
	_, err := importsettings.Parse(d)
	if err != nil {
		t.Fatal(err)
	}
}
