package l10n

import "testing"

func TestCSVRoundTrip(t *testing.T) {
	b, e := ExportCSV(StringTable{Locale: "en", Strings: map[string]string{"b": "B", "a": "A"}})
	if e != nil {
		t.Fatal(e)
	}
	x, e := ImportCSV(b)
	if e != nil || x.Strings["a"] != "A" {
		t.Fatalf("%+v %v", x, e)
	}
}
