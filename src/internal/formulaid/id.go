// Package formulaid defines the optional opaque identifier in editable PDFs.
// An ID groups snapshots only. It is never a path or a credential.
package formulaid

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

func New() string {
	var bytes [16]byte
	rand.Read(bytes[:])
	return hex.EncodeToString(bytes[:])
}

func Valid(s string) bool {
	if len(s) != 32 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil && strings.ToLower(s) == s
}
