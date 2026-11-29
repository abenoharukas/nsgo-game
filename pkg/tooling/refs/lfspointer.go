package refs

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

type LFSPointer struct {
	OID  string
	Size int64
}

func ParseLFSPointer(data []byte) (LFSPointer, bool) {
	s := string(data)
	if !strings.HasPrefix(s, "version https://git-lfs.github.com/spec/v1\n") {
		return LFSPointer{}, false
	}
	var p LFSPointer
	for _, line := range strings.Split(s, "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == "oid" && strings.HasPrefix(f[1], "sha256:") {
			p.OID = strings.TrimPrefix(f[1], "sha256:")
		}
		if len(f) == 2 && f[0] == "size" {
			for _, c := range f[1] {
				if c < '0' || c > '9' {
					return LFSPointer{}, false
				}
			}
			for _, c := range f[1] {
				p.Size = p.Size*10 + int64(c-'0')
			}
		}
	}
	if len(p.OID) != 64 {
		return LFSPointer{}, false
	}
	if _, e := hex.DecodeString(p.OID); e != nil {
		return LFSPointer{}, false
	}
	return p, true
}
func ContentSHA256(data []byte) string { h := sha256.Sum256(data); return hex.EncodeToString(h[:]) }
