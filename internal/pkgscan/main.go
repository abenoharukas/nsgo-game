package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/game/internal/repocheck"
)

// looseExtensions are the files shipped beside the packages that are plain text, not archives: the install scripts and the checksums.
var looseExtensions = []string{".sha256", ".sh", ".ps1", ".md", ".xml"}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./internal/pkgscan <package or file>...")
		os.Exit(2)
	}
	failed := false
	for _, arg := range os.Args[1:] {
		if err := scanPath(arg); err != nil {
			failed = true
			fmt.Fprintf(os.Stderr, "%s: %v\n", arg, err)
		}
	}
	if failed {
		os.Exit(1)
	}
}

// scanPath scans one package or one loose file. A format the standard library cannot unpack is reported on stdout and skipped, because the point is to scan what can be unpacked, not to fail the run over a disk image; every other error fails the run.
func scanPath(path string) error {
	if slices.Contains(looseExtensions, strings.ToLower(filepath.Ext(path))) {
		return report(path, mustScanLoose(path))
	}
	dir, err := Unpack(path)
	if errors.Is(err, ErrUnscannable) {
		fmt.Printf("%s: skipped: %v\n", filepath.Base(path), err)
		return nil
	}
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	findings, err := scanDir(dir)
	if err != nil {
		return err
	}
	return report(path, findings)
}

// scanDir walks a directory and applies the repository's privacy rules to every file in it.
func scanDir(dir string) ([]repocheck.Finding, error) {
	var names []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		names = append(names, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	return repocheck.ScanPrivacy(os.DirFS(dir), names)
}

// mustScanLoose applies the same rules to one loose file, such as an install script shipped beside the packages.
func mustScanLoose(path string) []repocheck.Finding {
	dir, base := filepath.Split(path)
	findings, err := repocheck.ScanPrivacy(os.DirFS(dir), []string{base})
	if err != nil {
		err = fmt.Errorf("%s: %w", base, err)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return findings
}

// report prints the findings for one package and returns an error when there are any.
func report(path string, findings []repocheck.Finding) error {
	if len(findings) == 0 {
		fmt.Printf("%s: clean\n", filepath.Base(path))
		return nil
	}
	for _, f := range findings {
		fmt.Fprintf(os.Stderr, "%s: %s\n", filepath.Base(path), f)
	}
	return fmt.Errorf("%d private finding(s); rotate real credentials first, then fix the package", len(findings))
}
