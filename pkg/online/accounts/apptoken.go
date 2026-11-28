package accounts

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// AppAccountToken returns the stable UUID that StoreKit associates with an account.
// Account IDs are 32 hexadecimal characters. Invalid IDs return an empty string.
func AppAccountToken(accountID string) string {
	id := strings.TrimSpace(accountID)
	raw, err := hex.DecodeString(id)
	if err != nil || len(raw) != 16 {
		return ""
	}
	// Derive a UUID-shaped value from the account ID without exposing the account ID directly.
	sum := sha256.Sum256(raw)
	b := sum[:16]
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b[0:4]) + "-" + hex.EncodeToString(b[4:6]) + "-" + hex.EncodeToString(b[6:8]) + "-" + hex.EncodeToString(b[8:10]) + "-" + hex.EncodeToString(b[10:16])
}
