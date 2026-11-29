package tags_test

import (
	"testing"

	"github.com/nsgo-dev/game/internal/formattest"
	"github.com/nsgo-dev/game/pkg/tags"
)

func TestFormatConformance(t *testing.T) {
	formattest.Run(t, formattest.Format[*tags.Set]{
		Decode: tags.Parse,
		Encode: tags.Encode,
		Files:  []string{"testdata/tags.yaml"},
		Doc:    "tags",
	})
}
