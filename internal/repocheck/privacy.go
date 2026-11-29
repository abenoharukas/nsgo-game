// Privacy rules shared by the repository scan (TestNoPrivateFindings) and the release package scan (internal/pkgscan): the file names, personal paths and credential shapes the repository refuses to carry.
package repocheck

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// PrivacyExemptionsPath is the versioned list of reviewed privacy findings that are safe to keep, relative to the repository root.
const PrivacyExemptionsPath = "internal/repocheck/testdata/privacy-exemptions.yaml"

// Exemption allows the findings in one tracked file: only those whose matched text contains Pattern, or every finding in the file when Pattern is empty.
type Exemption struct {
	Path    string `yaml:"path"`
	Pattern string `yaml:"pattern,omitempty"`
	Reason  string `yaml:"reason"`
}

// Exemptions is the document stored at privacyExemptionsPath.
type Exemptions struct {
	Version int         `yaml:"version"`
	Entries []Exemption `yaml:"entries"`
}

// Finding is one rule hit in one tracked file.
type Finding struct {
	Path  string
	Line  int
	Rule  string
	Match string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s:%d: %s %q", f.Path, f.Line, f.Rule, f.Match)
}

var (
	// privateFileName matches the base names of files that hold credentials or machine-local state.
	privateFileName = regexp.MustCompile(`(?i)^(?:\.env(?:\..+)?|\.npmrc|\.pypirc|\.netrc|\.git-credentials|id_(?:rsa|dsa|ecdsa|ed25519)|.+\.(?:pem|key|p8|p12|pfx|jks|keystore|mobileprovision)|\.DS_Store)$`)

	// personalPath matches a home directory on macOS, Linux or Windows; group 1 is the path up to and including the separator after the user name, group 2 the user name. It does not match after a letter, digit or dot, so a URL path such as example.com/home/docs/ is not a home directory.
	personalPath = regexp.MustCompile(`(?m)(?:^|[^A-Za-z0-9_.-])((?:/(?:Users|home)/|[A-Za-z]:(?:\\\\|\\|/)Users(?:\\\\|\\|/))([A-Za-z0-9._-]+)(?:/|\\))`)

	// secretRules match credential formats with a recognisable shape, so a hit is very likely a real key rather than a word in prose.
	secretRules = []struct {
		name    string
		pattern *regexp.Regexp
	}{
		{"AWS access key", regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
		{"GitHub token", regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{60,})`)},
		{"Anthropic API key", regexp.MustCompile(`\bsk-ant-(?:api|admin)\d{2}-[A-Za-z0-9_-]{80,}`)},
		{"OpenAI API key", regexp.MustCompile(`\bsk-(?:proj-|svcacct-)?[A-Za-z0-9_-]{20,}T3BlbkFJ[A-Za-z0-9_-]{20,}`)},
		{"Slack token", regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}`)},
		{"Google API key", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}`)},
		{"Stripe live key", regexp.MustCompile(`\b(?:sk|rk)_live_[0-9A-Za-z]{24,}`)},
		// A key block counts only with a body that looks like base64, so tests that build "BEGIN PRIVATE KEY" around a short fake body do not fire.
		{"private key block", regexp.MustCompile(`-----BEGIN (?:[A-Z]+ )*PRIVATE KEY-----(?:\r?\n|\\r?\\n)[A-Za-z0-9+/=]{40,}`)},
		{"secret assignment", regexp.MustCompile(`(?im)(?:^|[^A-Za-z0-9])(?:api[_-]?key|access[_-]?key|secret|token|password|passwd)["']?\s*[:=]\s*["'][A-Za-z0-9+/_=]{32,}["']`)},
	}

	// placeholderUsers are user names that docs and tests use for a home directory that belongs to nobody.
	placeholderUsers = map[string]bool{
		"you": true, "your-name": true, "yourname": true, "user": true, "username": true, "me": true,
		"name": true, "test": true, "example": true, "someone": true, "runner": true, "Shared": true,
	}
)

// ParsePrivacyExemptions decodes and validates an exemptions document: version 1, unknown fields refused, every entry with a clean relative path and a reason, sorted by path and pattern without duplicates.
func ParsePrivacyExemptions(data []byte) (Exemptions, error) {
	var x Exemptions
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&x); err != nil {
		return x, fmt.Errorf("privacy exemptions: %w", err)
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return x, errors.New("privacy exemptions: want exactly one YAML document")
	}
	if x.Version != 1 {
		return x, fmt.Errorf("privacy exemptions: version %d, want 1", x.Version)
	}
	for i, e := range x.Entries {
		if !fs.ValidPath(e.Path) || e.Path == "." {
			return x, fmt.Errorf("privacy exemptions: entry %d: path %q is not a clean repository-relative path", i, e.Path)
		}
		if strings.TrimSpace(e.Reason) == "" {
			return x, fmt.Errorf("privacy exemptions: entry %d (%s): reason is required", i, e.Path)
		}
		if i > 0 {
			prev := x.Entries[i-1]
			switch c := cmp.Or(cmp.Compare(prev.Path, e.Path), cmp.Compare(prev.Pattern, e.Pattern)); {
			case c == 0:
				return x, fmt.Errorf("privacy exemptions: entry %d (%s): duplicate path and pattern", i, e.Path)
			case c > 0:
				return x, fmt.Errorf("privacy exemptions: entry %d (%s): entries must be sorted by path, then pattern", i, e.Path)
			}
		}
	}
	return x, nil
}

// EncodePrivacyExemptions writes the document in the committed layout, so a parse and encode round trip reproduces the file.
func EncodePrivacyExemptions(x Exemptions) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(x); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ScanPrivacy applies the file name, personal path and secret rules to the named files of fsys. Symbolic links, directories (such as submodules), missing files and binary files (any NUL byte) are skipped.
func ScanPrivacy(fsys fs.FS, names []string) ([]Finding, error) {
	var out []Finding
	for _, name := range names {
		if base := path.Base(name); privateFileName.MatchString(base) {
			out = append(out, Finding{Path: name, Rule: "private file", Match: base})
			continue
		}
		info, err := fs.Lstat(fsys, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		if bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		text := string(data)
		lineAt := func(i int) int { return strings.Count(text[:i], "\n") + 1 }
		for _, m := range personalPath.FindAllStringSubmatchIndex(text, -1) {
			if placeholderUsers[text[m[4]:m[5]]] {
				continue
			}
			out = append(out, Finding{Path: name, Line: lineAt(m[2]), Rule: "personal path", Match: text[m[2]:m[3]]})
		}
		for _, r := range secretRules {
			for _, m := range r.pattern.FindAllStringIndex(text, -1) {
				out = append(out, Finding{Path: name, Line: lineAt(m[0]), Rule: r.name, Match: text[m[0]:m[1]]})
			}
		}
	}
	return out, nil
}

// ApplyPrivacyExemptions drops the exempted findings and returns the rest, with the entries that exempted nothing.
func ApplyPrivacyExemptions(findings []Finding, x Exemptions) (kept []Finding, unused []Exemption) {
	used := make([]bool, len(x.Entries))
	for _, f := range findings {
		exempt := false
		for i, e := range x.Entries {
			if e.Path == f.Path && (e.Pattern == "" || strings.Contains(f.Match, e.Pattern)) {
				used[i], exempt = true, true
			}
		}
		if !exempt {
			kept = append(kept, f)
		}
	}
	for i, e := range x.Entries {
		if !used[i] {
			unused = append(unused, e)
		}
	}
	return kept, unused
}
