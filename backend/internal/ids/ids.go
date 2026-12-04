package ids

import (
	"crypto/rand"
	"encoding/hex"
)

// New returns a random ID made of n random bytes, written as hex text.
func New(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}