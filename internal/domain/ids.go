package domain

import (
	"crypto/rand"
	"encoding/hex"
)

// NewID returns prefix followed by 16 random hex characters (64 bits). Identifiers are primary keys,
// so they are long enough to stay collision-free even for imports with tens of thousands of entries.
func NewID(prefix string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand does not fail on supported platforms; a constant would be worse than panicking.
		panic("domain.NewID: " + err.Error())
	}

	return prefix + hex.EncodeToString(b[:])
}
