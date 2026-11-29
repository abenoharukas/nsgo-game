// pkgscan unpacks the editor release packages safely and scans their contents with the repository's privacy rules (internal/repocheck), so a build step that picked up a local credential cannot reach a published package.
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ErrUnscannable marks a package whose format archive/zip and archive/tar cannot unpack, such as a macOS disk image or a Windows installer; the caller skips it rather than failing.
var ErrUnscannable = errors.New("format cannot be unpacked")

// maxEntrySize and maxTotalSize cap one archive entry and one package's unpacked contents, so a crafted archive cannot exhaust the disk it unpacks onto.
const (
	maxEntrySize = 256 << 20
	maxTotalSize = 1 << 30
)

// unpack unpacks the package file at path into a fresh temporary directory and returns its path. The caller removes the directory. Formats the standard library cannot unpack return an error wrapping ErrUnscannable; every other refusal (traversal entries, links, control characters, oversized entries, a broken archive) is a plain error.
func Unpack(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "pkgscan-")
	if err != nil {
		return "", err
	}
	base := filepath.Base(path)
	switch {
	case strings.HasSuffix(base, ".zip"):
		err = unpackZip(data, dir)
	case strings.HasSuffix(base, ".tar.gz") || strings.HasSuffix(base, ".tgz"):
		err = unpackGzipTar(data, dir)
	case strings.HasSuffix(base, ".tar"):
		err = unpackTar(data, dir)
	case strings.HasSuffix(base, ".deb"):
		err = unpackDeb(data, dir)
	case strings.HasSuffix(base, ".dmg"):
		err = fmt.Errorf("%w: %s is a macOS disk image", ErrUnscannable, base)
	case strings.HasSuffix(base, ".exe"):
		err = fmt.Errorf("%w: %s is a Windows installer", ErrUnscannable, base)
	case strings.HasSuffix(base, ".AppImage"):
		err = fmt.Errorf("%w: %s is a squashfs image", ErrUnscannable, base)
	default:
		err = fmt.Errorf("unknown package format: %s", base)
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// unpackZip writes every regular entry of a zip archive into dir.
func unpackZip(data []byte, dir string) error {
	zr, err := zip.NewReader(strings.NewReader(string(data)), int64(len(data)))
	if err != nil {
		return err
	}
	var total int64
	for _, f := range zr.File {
		if f.Mode().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() {
			return fmt.Errorf("entry %q: not a regular file", f.Name)
		}
		if err := cleanEntry(f.Name); err != nil {
			return err
		}
		if f.UncompressedSize64 > maxEntrySize {
			return fmt.Errorf("entry %q: %d bytes, over the %d-byte cap", f.Name, f.UncompressedSize64, maxEntrySize)
		}
		if total += int64(f.UncompressedSize64); total > maxTotalSize {
			return fmt.Errorf("unpacked contents over the %d-byte cap", maxTotalSize)
		}
		if err := writeEntry(dir, f.Name, int64(f.UncompressedSize64), func(w io.Writer) (int64, error) {
			rc, err := f.Open()
			if err != nil {
				return 0, err
			}
			defer rc.Close()
			return io.Copy(w, rc)
		}); err != nil {
			return err
		}
	}
	return nil
}

// unpackGzipTar gunzips the file and unpacks the tar inside it.
func unpackGzipTar(data []byte, dir string) error {
	gz, err := gzip.NewReader(strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	defer gz.Close()
	return unpackTarReader(gz, dir)
}

// unpackTar unpacks an uncompressed tar archive.
func unpackTar(data []byte, dir string) error {
	return unpackTarReader(strings.NewReader(string(data)), dir)
}

// unpackDeb unpacks the ar archive of a .deb and the data.tar.gz member inside it, the only member that carries the package's files. The Debian packages nsgo build writes are always gzip-compressed.
func unpackDeb(data []byte, dir string) error {
	const arMagic = "!<arch>\n"
	if len(data) < len(arMagic) || string(data[:len(arMagic)]) != arMagic {
		return errors.New("not an ar archive")
	}
	pos := int64(len(arMagic))
	for pos+60 <= int64(len(data)) {
		header := string(data[pos : pos+60])
		name := strings.TrimRight(header[:16], " /") // ar pads the name with spaces and ends it with a slash
		size, err := parseArSize(header[48:58])
		if err != nil {
			return fmt.Errorf("member %q: %w", name, err)
		}
		pos += 60
		body := data[pos:min(pos+size, int64(len(data)))]
		pos += size
		if pos%2 == 1 {
			pos++ // ar members are two-byte aligned
		}
		switch name {
		case "data.tar.gz":
			return unpackGzipTar(body, dir)
		case "data.tar.xz", "data.tar.zst", "data.tar.bz2":
			return fmt.Errorf("member %s: %w: only gzip-compressed data members are supported", name, ErrUnscannable)
		}
	}
	return errors.New("no data.tar.gz member")
}

// unpackTarReader writes every regular entry of a tar stream into dir. Symbolic and hard links, special file types, absolute paths, .. segments, backslashes, control characters and oversized entries are refused, so nothing can leave the unpack directory.
func unpackTarReader(r io.Reader, dir string) error {
	tr := tar.NewReader(r)
	var total int64
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := cleanEntry(hdr.Name); err != nil {
				return err
			}
			continue
		case tar.TypeReg:
		default:
			return fmt.Errorf("entry %q: link or special file type %q is refused", hdr.Name, string(hdr.Typeflag))
		}
		if err := cleanEntry(hdr.Name); err != nil {
			return err
		}
		if hdr.Size > maxEntrySize {
			return fmt.Errorf("entry %q: %d bytes, over the %d-byte cap", hdr.Name, hdr.Size, maxEntrySize)
		}
		if total += hdr.Size; total > maxTotalSize {
			return fmt.Errorf("unpacked contents over the %d-byte cap", maxTotalSize)
		}
		if err := writeEntry(dir, hdr.Name, hdr.Size, func(w io.Writer) (int64, error) {
			return io.Copy(w, tr)
		}); err != nil {
			return err
		}
	}
}

// cleanEntry refuses the entry names that could leave the unpack directory: absolute paths, .. segments, backslashes, and control characters.
func cleanEntry(name string) error {
	if name == "" {
		return errors.New("empty entry name")
	}
	if strings.HasPrefix(name, "/") {
		return fmt.Errorf("entry %q: absolute path", name)
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == ".." {
			return fmt.Errorf("entry %q: .. segment", name)
		}
	}
	for _, r := range name {
		if r == '\\' || r < 0x20 || r == 0x7f {
			return fmt.Errorf("entry %q: control character or backslash", name)
		}
	}
	return nil
}

// writeEntry writes one archive entry into dir/name and refuses the write when the content's actual length differs from the size its header declared.
func writeEntry(dir, name string, size int64, copy func(io.Writer) (int64, error)) error {
	target := filepath.Join(dir, filepath.FromSlash(name))
	if !strings.HasPrefix(target, dir+string(filepath.Separator)) {
		return fmt.Errorf("entry %q: resolves outside the unpack directory", name)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	n, err := copy(f)
	if err != nil {
		return err
	}
	if n != size {
		return fmt.Errorf("entry %q: wrote %d bytes, its header declared %d", name, n, size)
	}
	return nil
}

// parseArSize reads the ten-byte decimal size field of an ar member header.
func parseArSize(field string) (int64, error) {
	field = strings.TrimSpace(field)
	var n int64
	for _, c := range field {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("size %q is not a number", field)
		}
		n = n*10 + int64(c-'0')
	}
	return n, nil
}
