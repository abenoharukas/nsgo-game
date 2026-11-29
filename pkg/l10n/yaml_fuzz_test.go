package l10n

import "testing"

func FuzzParseYAML(f *testing.F) {
	f.Add([]byte("version: 1\nlocale: en\nstrings:\n  hello: Hello\n"))
	f.Add([]byte(""))
	f.Fuzz(func(t *testing.T, b []byte) {
		cat, err := ParseYAML(b)
		if err != nil {
			return
		}
		out, err := EncodeYAML(cat)
		if err != nil {
			t.Fatalf("encode: %v", err)
		}
		if _, err := ParseYAML(out); err != nil {
			t.Fatalf("roundtrip: %v", err)
		}
	})
}
