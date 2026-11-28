package l10n

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
)

// ExportCSV writes key,locale,value rows for a string table in sorted key order.
func ExportCSV(t StringTable) ([]byte, error) {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	if err := w.Write([]string{"key", t.Locale, "value"}); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(t.Strings))
	for k := range t.Strings {
		keys = append(keys, k)
	}
	sortStrings(keys)
	for _, k := range keys {
		if err := w.Write([]string{k, t.Locale, t.Strings[k]}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return b.Bytes(), w.Error()
}

// ImportCSV reads key,locale,value rows into a StringTable.
func ImportCSV(data []byte) (StringTable, error) {
	r := csv.NewReader(bytes.NewReader(data))
	h, e := r.Read()
	if e != nil {
		return StringTable{}, e
	}
	if len(h) != 3 || h[0] != "key" {
		return StringTable{}, fmt.Errorf("l10n: CSV header must be key, locale, value")
	}
	t := StringTable{Version: StringTableVersion, Locale: h[1], Strings: map[string]string{}}
	for {
		row, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return StringTable{}, e
		}
		if len(row) != 3 || row[1] != t.Locale {
			return StringTable{}, fmt.Errorf("l10n: invalid CSV row")
		}
		if _, ok := t.Strings[row[0]]; ok {
			return StringTable{}, fmt.Errorf("l10n: duplicate key %q", row[0])
		}
		t.Strings[row[0]] = row[2]
	}
	return t, nil
}
func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}
