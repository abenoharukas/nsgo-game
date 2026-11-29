package tags_test

import (
	"testing"

	"github.com/nsgo-dev/game/internal/loaderrtest"
	"github.com/nsgo-dev/game/pkg/tags"
)

func TestParseLoadErrors(t *testing.T) {
	t.Run("unknown field", func(t *testing.T) {
		data := []byte("version: 1\ntags:\n  - name: status\n    color: red\n")
		_, err := tags.Parse(data)
		loaderrtest.Expect(t, err, "", 4)
	})

	t.Run("malformed name", func(t *testing.T) {
		data := []byte("version: 1\ntags:\n  - name: status\n  - name: bad tag\n")
		_, err := tags.Parse(data)
		loaderrtest.ExpectField(t, err, "", data, "tags[1].name")
	})

	t.Run("duplicate name", func(t *testing.T) {
		data := []byte("version: 1\ntags:\n  - name: status\n  - name: weapon\n  - name: status\n")
		_, err := tags.Parse(data)
		loaderrtest.ExpectField(t, err, "", data, "tags[2].name")
	})
}

func TestParseQueryNamesLoadErrors(t *testing.T) {
	data := []byte("all: [status]\nanyOf:\n  - any: [weapon]\n    some: [status]\n")
	_, err := tags.ParseQueryNames(data)
	loaderrtest.Expect(t, err, "", 4)
}
