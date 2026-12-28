package password

import (
	"strings"
	"testing"
)

func TestNFRSEC01_HashIsArgon2id(t *testing.T) {
	const password = "correct horse battery"
	hash := Argon2id{}.Hash(password)
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("hash %q does not name Argon2id and its parameters", hash)
	}
	if strings.Contains(hash, password) {
		t.Error("the hash contains the password")
	}
}

func TestVerify(t *testing.T) {
	// 128 characters of two bytes each: the longest password allowed by the API contract.
	long := strings.Repeat("ж", 128)
	for _, password := range []string{"correct horse battery", long} {
		hash := Argon2id{}.Hash(password)
		if ok, err := (Argon2id{}).Verify(password, hash); err != nil || !ok {
			t.Errorf("the right password: %v, %v", ok, err)
		}
		if ok, err := (Argon2id{}).Verify(password[:len(password)-2], hash); err != nil || ok {
			t.Errorf("a shorter password: %v, %v", ok, err)
		}
	}
}

func TestSamePasswordGivesDifferentHashes(t *testing.T) {
	if (Argon2id{}).Hash("same password") == (Argon2id{}).Hash("same password") {
		t.Error("two hashes of one password are equal: the salt is not random")
	}
}

// The hash comes from the reference implementation of Argon2:
// echo -n password | argon2 somesalt -id -t 2 -m 16 -p 1 -l 32
func TestVerifyReferenceHashWithOtherParameters(t *testing.T) {
	const hash = "$argon2id$v=19$m=65536,t=2,p=1$c29tZXNhbHQ$CTFhFdXPJO1aFaMaO6Mm5c8y7cJHAph8ArZWb2GRPPc"
	if ok, err := (Argon2id{}).Verify("password", hash); err != nil || !ok {
		t.Errorf("got %v, %v", ok, err)
	}
}

func TestVerifyRefusesUnknownFormat(t *testing.T) {
	for _, hash := range []string{
		"", "not-a-real-hash",
		"$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy",
		"$argon2id$v=19$m=0,t=2,p=1$c29tZXNhbHQ$CTFhFdXPJO1a",
		"$argon2id$v=19$m=19456,t=2,p=1$$",
		"$argon2id$v=16$m=19456,t=2,p=1$c29tZXNhbHQ$CTFhFdXPJO1a",
	} {
		if ok, err := (Argon2id{}).Verify("password", hash); err == nil || ok {
			t.Errorf("Verify with %q: %v, %v; want an error", hash, ok, err)
		}
	}
}
