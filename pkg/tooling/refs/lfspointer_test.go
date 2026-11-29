package refs

import "testing"

func TestLFSPointer(t *testing.T) {
	p, ok := ParseLFSPointer([]byte("version https://git-lfs.github.com/spec/v1\noid sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\nsize 12\n"))
	if !ok || p.Size != 12 {
		t.Fatal(p, ok)
	}
	if _, ok := ParseLFSPointer([]byte("version https://git-lfs.github.com/spec/v1\noid sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\nsize 12")); !ok {
		t.Fatal("pointer without trailing newline was rejected")
	}
}
