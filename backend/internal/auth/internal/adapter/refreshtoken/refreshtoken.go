package refreshtoken

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

const tokenBytes = 32

type Generator struct{}

func (Generator) New() (token, hash string) {
	b := make([]byte, tokenBytes)
	rand.Read(b) // never returns an error
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, Generator{}.Hash(token)
}

// Hash uses SHA-256 and not Argon2: the token is a random value of 256 bits, so it cannot
// be guessed like a password, and the same token must always give the same hash.
func (Generator) Hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
