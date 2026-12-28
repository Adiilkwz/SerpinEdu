package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters recommended by the OWASP Password Storage Cheat Sheet.
const (
	memoryKiB = 19 * 1024
	passes    = 2
	threads   = 1
	saltBytes = 16
	keyBytes  = 32
)

// Argon2id hashes and checks passwords.
type Argon2id struct{}

var errFormat = errors.New("password: unknown hash format")

// Hash returns the hash in the PHC format. The parameters are stored in it, so they can be
// raised later without losing the existing passwords.
func (Argon2id) Hash(password string) string {
	salt := make([]byte, saltBytes)
	rand.Read(salt) // never returns an error
	key := argon2.IDKey([]byte(password), salt, passes, memoryKiB, threads, keyBytes)
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memoryKiB, passes, threads, enc.EncodeToString(salt), enc.EncodeToString(key))
}

// Verify tells whether the password matches the hash.
func (Argon2id) Verify(password, hash string) (bool, error) {
	p, err := parse(hash)
	if err != nil {
		return false, err
	}
	key := argon2.IDKey([]byte(password), p.salt, p.passes, p.memory, p.threads, uint32(len(p.key)))
	return subtle.ConstantTimeCompare(key, p.key) == 1, nil
}
