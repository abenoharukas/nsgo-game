package text

import "github.com/clipperhouse/uax29/v2/graphemes"

// GraphemeClusters splits s into user-perceived characters according to
// Unicode extended grapheme cluster rules. A cluster keeps combining marks,
// regional-indicator flags, and emoji ZWJ sequences together.
func GraphemeClusters(s string) []string {
	if s == "" {
		return nil
	}
	iter := graphemes.FromString(s)
	clusters := make([]string, 0, len(s))
	for iter.Next() {
		clusters = append(clusters, iter.Value())
	}
	return clusters
}
