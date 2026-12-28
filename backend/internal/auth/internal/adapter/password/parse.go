package password

import (
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type parsedHash struct {
	memory  uint32
	passes  uint32
	threads uint8
	salt    []byte
	key     []byte
}

func parse(hash string) (parsedHash, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return parsedHash{}, errFormat
	}
	if parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return parsedHash{}, errFormat
	}
	var p parsedHash
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memory, &p.passes, &p.threads); err != nil {
		return parsedHash{}, errFormat
	}
	var err error
	if p.salt, err = base64.RawStdEncoding.DecodeString(parts[4]); err != nil {
		return parsedHash{}, errFormat
	}
	if p.key, err = base64.RawStdEncoding.DecodeString(parts[5]); err != nil {
		return parsedHash{}, errFormat
	}
	if p.memory == 0 || p.passes == 0 || p.threads == 0 || len(p.salt) == 0 || len(p.key) == 0 {
		return parsedHash{}, errFormat
	}
	return p, nil
}
