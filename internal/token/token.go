// Package token mints and hashes the opaque secrets DevRoom hands out:
// refresh tokens and invite tokens. Both follow the same rule — the raw value
// is shown to the holder once, and only its hash is ever stored.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// Bytes of entropy in a token. 32 bytes is far past guessing range.
const size = 32

// Random returns n cryptographically random bytes, encoded so they are safe
// in a URL or a cookie value.
func Random(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Hash is what gets stored. Plain SHA-256 is right here, unlike for passwords:
// the input is already 32 random bytes, so there is nothing to brute-force and
// no salt to add.
func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// New returns a token to give away and the hash to store.
func New() (raw, hash string, err error) {
	raw, err = Random(size)
	if err != nil {
		return "", "", err
	}
	return raw, Hash(raw), nil
}
