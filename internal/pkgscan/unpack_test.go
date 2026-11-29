package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/game/internal/repocheck"
)

// fakeAWSKey and fakeGitHubToken assemble credential-shaped values from halves, so this file does not itself contain a value the repository scan would refuse.
func fakeAWSKey() string {
	return "AKIA" + "IOSFODNN7" + "EXAMPLE"
}

func fakeGitHubToken() string {
	return "ghp_" + strings.Repeat("A2c", 13) + "x"
}

type tarEntry struct {
	name     string
	typeflag byte
	linkname string
	body     string
}

// writeTarGz assembles a gzip-compressed tar archive with the given entries.
func writeTarGz(t *testing.T, path string, entries ...tarEntry) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		size := int64(len(e.body))
		if err := tw.WriteHeader(&tar.Header{Name: e.name, Typeflag: e.typeflag, Linkname: e.linkname, Size: size}); err != nil {
			t.Fatal(err)
		}
		if e.body != "" {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

type zipEntry struct {
	name string
	body string
}

// writeZip assembles a zip archive with the given entries.
func writeZip(t *testing.T, path string, entries ...zipEntry) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// writeDeb assembles the ar layout nsgo build writes: debian-binary, control.tar.gz and data.tar.gz, the last holding payload.
func writeDeb(t *testing.T, path, payload string) {
	t.Helper()
	control := mustTarGz(t, tarEntry{name: "DEBIAN/control", body: "Package: x\n"})
	data := mustTarGz(t, tarEntry{name: "usr/bin/nsgo-game-editor", body: payload})

	var ar bytes.Buffer
	ar.WriteString("!<arch>\n")
	for _, member := range []struct {
		name string
		body []byte
	}{{"debian-binary", []byte("2.0\n")}, {"control.tar.gz", control}, {"data.tar.gz", data}} {
		ar.WriteString(fmtArHeader(member.name, len(member.body)))
		ar.Write(member.body)
		if len(member.body)%2 == 1 {
			ar.WriteByte('\n') // ar members are two-byte aligned
		}
	}
	if err := os.WriteFile(path, ar.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// mustTarGz assembles one gzip-compressed tar with one entry.
func mustTarGz(t *testing.T, e tarEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: e.name, Size: int64(len(e.body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(e.body)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fmtArHeader lays out the 60-byte ar member header: name, mtime, uid, gid, mode, size and the magic terminator.
func fmtArHeader(name string, size int) string {
	nameField := name + "/"
	if len(nameField) < 16 {
		nameField += strings.Repeat(" ", 16-len(nameField))
	}
	header := fmt.Sprintf("%s%-12s%-6s%-6s%-8s%10d`\n", nameField, "0", "0", "0", "100644", size)
	if len(header) != 60 {
		panic(fmt.Sprintf("ar header is %d bytes, want 60", len(header)))
	}
	return header
}

func TestCleanEntryRefuses(t *testing.T) {
	for name, bad := range map[string]string{
		"absolute path":   "/etc/passwd",
		".. segment":      "a/../../etc/passwd",
		"backslash":       `a\b`,
		"control char":    "bad\x01name",
		"empty":           "",
		"dot segment dot": "a/..",
	} {
		if err := cleanEntry(bad); err == nil {
			t.Errorf("%s: accepted %q", name, bad)
		}
	}
	for _, ok := range []string{"usr/bin/nsgo-game-editor", "DEBIAN/control", "docs/readme.md"} {
		if err := cleanEntry(ok); err != nil {
			t.Errorf("refused %q: %v", ok, err)
		}
	}
}

func TestRefusesTraversalEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pkg.tar.gz")
	writeTarGz(t, path, tarEntry{name: "../evil.txt", body: "x"})
	if _, err := Unpack(path); err == nil || errors.Is(err, ErrUnscannable) {
		t.Errorf("accepted a .. entry: %v", err)
	}
}

func TestRefusesLinkEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pkg.tar.gz")
	writeTarGz(t, path, tarEntry{name: "link", typeflag: tar.TypeSymlink, linkname: "../../../etc/passwd"})
	if _, err := Unpack(path); err == nil || errors.Is(err, ErrUnscannable) {
		t.Errorf("accepted a symlink entry: %v", err)
	}
}

func TestRefusesControlCharacterName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pkg.zip")
	writeZip(t, path, zipEntry{name: "bad\x01name", body: "x"})
	if _, err := Unpack(path); err == nil || errors.Is(err, ErrUnscannable) {
		t.Errorf("accepted a control-character name: %v", err)
	}
}

func TestRefusesUndersizedEntry(t *testing.T) {
	// A tar header that declares more content than the archive holds must fail, not write a truncated file.
	path := filepath.Join(t.TempDir(), "pkg.tar")
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	if err := tw.WriteHeader(&tar.Header{Name: "big.bin", Size: 1 << 20}); err != nil {
		t.Fatal(err)
	}
	tw.Write([]byte("short"))
	tw.Close()
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Unpack(path); err == nil {
		t.Error("accepted an entry whose content is shorter than its header declares")
	}
}

func TestRefusesFakeCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pkg.tar.gz")
	writeTarGz(t, path, tarEntry{name: "assets/keys.txt", body: "aws = " + fakeAWSKey() + "\n"})
	dir, err := Unpack(path)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	findings, err := scanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) == 0 {
		t.Fatal("the scan found nothing in a package holding a fake cloud key")
	}
	if !strings.Contains(findings[0].String(), "assets/keys.txt") {
		t.Errorf("finding does not name the entry: %s", findings[0])
	}
}

func TestPassesCleanPackages(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		file string
		make func()
	}{
		{"editor-linux-x64.pkg.tar.gz", func() {
			writeTarGz(t, filepath.Join(dir, "editor-linux-x64.pkg.tar.gz"), tarEntry{name: "usr/bin/nsgo-game-editor", body: "binary text"})
		}},
		{"editor.zip", func() {
			writeZip(t, filepath.Join(dir, "editor.zip"), zipEntry{name: "docs/readme.md", body: "# Editor"})
		}},
		{"editor.deb", func() { writeDeb(t, filepath.Join(dir, "editor.deb"), "binary") }},
	}
	for _, c := range cases {
		c.make()
		unpacked, err := Unpack(filepath.Join(dir, c.file))
		if err != nil {
			t.Fatalf("%s: %v", c.file, err)
		}
		findings, err := scanDir(unpacked)
		os.RemoveAll(unpacked)
		if err != nil {
			t.Fatalf("%s: %v", c.file, err)
		}
		if len(findings) != 0 {
			t.Errorf("%s: findings: %v", c.file, findings)
		}
	}
}

func TestUnscannableFormatsAreMarked(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"editor-macos-arm64.dmg": "disk image", "editor-windows-x64-setup.exe": "installer", "editor-linux-x64.AppImage": "appimage"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := Unpack(path)
		if !errors.Is(err, ErrUnscannable) {
			t.Errorf("%s: want ErrUnscannable, got %v", name, err)
		}
	}
}

func TestScanRulesAreShared(t *testing.T) {
	// The repository scan and this package's scan share one rule set, so the same value is found either way.
	path := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(path, []byte("token = \""+fakeGitHubToken()+"\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := repocheck.ScanPrivacy(os.DirFS(filepath.Dir(path)), []string{filepath.Base(path)})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) == 0 {
		t.Fatal("the shared scan found nothing")
	}
}
