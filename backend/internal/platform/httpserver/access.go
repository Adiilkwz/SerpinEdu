package httpserver

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// Principal is the logged-in user who sent a request.
type Principal struct {
	UserID string
	Role   string
}

type Authenticator interface {
	// Authenticate returns the user of the token, or an error if the token is not valid.
	Authenticate(accessToken string) (Principal, error)
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func PrincipalFrom(ctx context.Context) (p Principal, ok bool) {
	p, ok = ctx.Value(principalKey{}).(Principal)
	return p, ok
}

func CurrentUserID(r *http.Request) (id string, ok bool) {
	p, ok := PrincipalFrom(r.Context())
	return p.UserID, ok
}

type accessMode int

const (
	accessUndeclared accessMode = iota
	accessPublic
	accessOptionalUser
	accessRoles
)

type Access struct {
	mode  accessMode
	roles []string
}

// Public opens a route to everyone; a token is not read. In the contract: security: [].
func Public() Access {
	return Access{mode: accessPublic}
}

func OptionalUser() Access {
	return Access{mode: accessOptionalUser}
}

func Roles(roles ...string) Access {
	return Access{mode: accessRoles, roles: slices.Clone(roles)}
}

// check returns an error if the access cannot be used for a route.
func (a Access) check(auth Authenticator) error {
	switch a.mode {
	case accessPublic:
		return nil
	case accessOptionalUser:
	case accessRoles:
		if len(a.roles) == 0 || slices.Contains(a.roles, "") {
			return fmt.Errorf("Roles needs at least one role and no empty role")
		}
	default:
		return fmt.Errorf("access is not declared; use Public, OptionalUser or Roles")
	}
	if auth == nil {
		return fmt.Errorf("the router has no Authenticator, but the route reads the access token")
	}
	return nil
}

func withAccess(auth Authenticator, a Access, next http.Handler) http.Handler {
	if a.mode == accessPublic {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers := r.Header.Values("Authorization")
		if len(headers) == 0 && a.mode == accessOptionalUser {
			next.ServeHTTP(w, r)
			return
		}

		token, ok := bearerToken(headers)
		if !ok {
			writeUnauthorized(w)
			return
		}
		p, err := auth.Authenticate(token)
		if err != nil {
			writeUnauthorized(w)
			return
		}
		if a.mode == accessRoles && !slices.Contains(a.roles, p.Role) {
			WriteError(w, http.StatusForbidden, CodeForbidden,
				"You do not have permission to perform this action.")
			return
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
}

func bearerToken(headers []string) (string, bool) {
	if len(headers) != 1 {
		return "", false
	}
	scheme, token, found := strings.Cut(headers[0], " ")
	token = strings.TrimSpace(token)
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", false
	}
	return token, true
}

func writeUnauthorized(w http.ResponseWriter) {
	WriteError(w, http.StatusUnauthorized, CodeUnauthorized, "Log in to continue.")
}
