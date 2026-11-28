package l10n

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// ExportCSV writes a key/locale table with deterministic column order.
func ExportCSV(w io.Writer, locales []string, rows map[string]map[string]string) error {
	cw := csv.NewWriter(w)
	header := append([]string{"key"}, locales...)
	if err := cw.Write(header); err != nil {
		return err
	}
	keys := make([]string, 0, len(rows))
	for k := range rows {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	for _, k := range keys {
		r := []string{k}
		for _, l := range locales {
			r = append(r, rows[k][l])
		}
		if err := cw.Write(r); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// ImportCSV reads the canonical key/locale table.
func ImportCSV(r io.Reader) ([]string, map[string]map[string]string, error) {
	cr := csv.NewReader(r)
	h, err := cr.Read()
	if err != nil {
		return nil, nil, err
	}
	if len(h) < 2 || h[0] != "key" {
		return nil, nil, fmt.Errorf("l10n: CSV header must start with key")
	}
	rows := map[string]map[string]string{}
	for {
		rec, e := cr.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, nil, e
		}
		if len(rec) != len(h) {
			return nil, nil, fmt.Errorf("l10n: CSV row has %d columns, want %d", len(rec), len(h))
		}
		m := map[string]string{}
		for i, l := range h[1:] {
			m[l] = rec[i+1]
		}
		rows[rec[0]] = m
	}
	return h[1:], rows, nil
}

// ValidatePlaceholders ensures translated text preserves every {name} placeholder.
func ValidatePlaceholders(source, translated string) error {
	want := placeholders(source)
	got := placeholders(translated)
	for k, n := range want {
		if got[k] != n {
			return fmt.Errorf("l10n: placeholder %q count %d, want %d", k, got[k], n)
		}
	}
	return nil
}
func placeholders(s string) map[string]int {
	m := map[string]int{}
	for {
		a := strings.IndexByte(s, '{')
		if a < 0 {
			break
		}
		s = s[a+1:]
		b := strings.IndexByte(s, '}')
		if b < 0 {
			break
		}
		m[s[:b]]++
		s = s[b+1:]
	}
	return m
}
