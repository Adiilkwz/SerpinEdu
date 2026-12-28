package token

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "a-test-secret-of-32-characters!!"

var (
	issuedAt = time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	student  = Access{UserID: "3e8a1f6b-2c4d-4e7f-8a9b-0c1d2e3f4a5b", Role: "student"}
)

// managerAt returns a Manager whose clock shows the given time.
func managerAt(at time.Time) *Manager {
	return NewManager(secret, 15*time.Minute, func() time.Time { return at })
}

func issue(t *testing.T) string {
	t.Helper()
	signed, err := managerAt(issuedAt).Issue(student)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return signed
}

func TestCheckReturnsUserAndRole(t *testing.T) {
	got, err := managerAt(issuedAt.Add(time.Minute)).Check(issue(t))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if got != student {
		t.Errorf("got %+v, want %+v", got, student)
	}
}

func TestNFRSEC02_AccessTokenLivesFifteenMinutes(t *testing.T) {
	signed := issue(t)

	if _, err := managerAt(issuedAt.Add(15*time.Minute - time.Second)).Check(signed); err != nil {
		t.Errorf("one second before the end: %v", err)
	}
	if _, err := managerAt(issuedAt.Add(15 * time.Minute)).Check(signed); err == nil {
		t.Error("the token is still accepted after 15 minutes")
	}
}

func TestTokenHoldsOnlyExpectedClaims(t *testing.T) {
	payload, err := base64.RawURLEncoding.DecodeString(strings.Split(issue(t), ".")[1])
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatalf("payload is not JSON: %v", err)
	}
	for _, name := range []string{"sub", "role", "iat", "exp"} {
		if _, ok := got[name]; !ok {
			t.Errorf("claim %q is missing", name)
		}
		delete(got, name)
	}
	if len(got) != 0 {
		t.Errorf("unexpected claims %v: the contents of a token are readable by anyone who has it", got)
	}
}

func TestCheckRefusesInvalidTokens(t *testing.T) {
	sign := func(method jwt.SigningMethod, key any, c jwt.Claims) string {
		t.Helper()
		signed, err := jwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		return signed
	}
	exp := jwt.NewNumericDate(issuedAt.Add(time.Hour))
	valid := claims{RegisteredClaims: jwt.RegisteredClaims{Subject: student.UserID, ExpiresAt: exp}, Role: "administrator"}

	// The role is changed to administrator, but the signature is still the old one.
	parts := strings.Split(issue(t), ".")
	forged := strings.Split(sign(jwt.SigningMethodHS256, []byte("another-secret-of-32-characters!"), valid), ".")

	tests := map[string]string{
		"empty":                   "",
		"not a token":             "abc",
		"changed contents":        parts[0] + "." + forged[1] + "." + parts[2],
		"signed with another key": strings.Join(forged, "."),
		"algorithm none":          sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"another HMAC algorithm":  sign(jwt.SigningMethodHS512, []byte(secret), valid),
		"without an end":          sign(jwt.SigningMethodHS256, []byte(secret), claims{RegisteredClaims: jwt.RegisteredClaims{Subject: student.UserID}, Role: "student"}),
		"without a user":          sign(jwt.SigningMethodHS256, []byte(secret), claims{RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: exp}, Role: "student"}),
		"without a role":          sign(jwt.SigningMethodHS256, []byte(secret), claims{RegisteredClaims: jwt.RegisteredClaims{Subject: student.UserID, ExpiresAt: exp}}),
	}
	for name, signed := range tests {
		t.Run(name, func(t *testing.T) {
			if got, err := managerAt(issuedAt).Check(signed); err == nil {
				t.Errorf("accepted as %+v", got)
			}
		})
	}

	if _, err := managerAt(issuedAt).Check(sign(jwt.SigningMethodHS256, []byte(secret), valid)); err != nil {
		t.Errorf("control token refused: %v", err)
	}
}

func TestIssueRequiresUserAndRole(t *testing.T) {
	for _, a := range []Access{{Role: "student"}, {UserID: student.UserID}} {
		if _, err := managerAt(issuedAt).Issue(a); err == nil {
			t.Errorf("Issue(%+v): expected an error", a)
		}
	}
}
