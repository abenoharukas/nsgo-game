package input

import "testing"

func TestGlyphSetRoundTripIsStable(t *testing.T) {
	raw := []byte("version: 1\ndevices:\n  keyboard:\n    KeyK:\n      label: '[K]'\n      icon: key_k\n      glyph: K\n    Space:\n      label: '[Space]'\n      icon: key_space\n      glyph: Space\n  xbox:\n    A:\n      label: '[A]'\n      icon: \"\"\n      glyph: A\n")
	g, err := ParseGlyphSet(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got := g.Devices["keyboard"]["Space"]; got != (Prompt{Label: "[Space]", Icon: "key_space", Glyph: "Space"}) {
		t.Fatalf("keyboard/Space = %+v", got)
	}
	out, err := EncodeGlyphSet(g)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(raw) {
		t.Fatalf("round trip changed the file:\n%s\nwant:\n%s", out, raw)
	}
	again, err := EncodeGlyphSet(g)
	if err != nil || string(again) != string(out) {
		t.Fatalf("encode is not deterministic: %v\n%s", err, again)
	}
}

func TestParseGlyphSetRejectsInvalid(t *testing.T) {
	cases := map[string]string{
		"unknown prompt field": "version: 1\ndevices:\n  keyboard:\n    Space:\n      typo: x\n",
		"unknown top field":    "version: 1\nextra: 1\ndevices:\n  keyboard:\n    Space: {label: x}\n",
		"missing version":      "devices:\n  keyboard:\n    Space: {label: x}\n",
		"wrong version":        "version: 2\ndevices:\n  keyboard:\n    Space: {label: x}\n",
		"no devices":           "version: 1\n",
		"empty device":         "version: 1\ndevices:\n  keyboard: {}\n",
		"empty entry":          "version: 1\ndevices:\n  keyboard:\n    Space: {}\n",
		"trailing document":    "version: 1\ndevices:\n  keyboard:\n    Space: {label: x}\n---\nversion: 1\n",
		"malformed trailing":   "version: 1\ndevices:\n  keyboard:\n    Space: {label: x}\n---\n[unclosed\n",
	}
	for name, raw := range cases {
		if _, err := ParseGlyphSet([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestEncodeGlyphSetRejectsInvalid(t *testing.T) {
	if _, err := EncodeGlyphSet(nil); err == nil {
		t.Fatal("nil glyph set encoded")
	}
	if _, err := EncodeGlyphSet(&GlyphSet{Version: 1, Devices: map[string]map[string]Prompt{"keyboard": {"Space": {}}}}); err == nil {
		t.Fatal("empty entry encoded")
	}
}
