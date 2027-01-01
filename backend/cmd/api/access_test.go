package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/authtest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

type operation struct {
	method, path string
	Roles        []string              `yaml:"x-roles"`
	Security     []map[string][]string `yaml:"security"`
}

// readOperations reads the operations of the API contract.
func readOperations(t *testing.T) []operation {
	t.Helper()
	data, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("read the contract: %v", err)
	}
	var contract struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(data, &contract); err != nil {
		t.Fatalf("parse the contract: %v", err)
	}
	var ops []operation
	for path, item := range contract.Paths {
		for method, node := range item {
			if !slices.Contains([]string{"get", "post", "put", "patch", "delete"}, method) {
				continue
			}
			op := operation{method: strings.ToUpper(method), path: path}
			if err := node.Decode(&op); err != nil {
				t.Fatalf("%s %s: %v", method, path, err)
			}
			if len(op.Roles) == 0 || op.Security == nil {
				t.Errorf("%s %s has no x-roles or no security in the contract", method, path)
			}
			ops = append(ops, op)
		}
	}
	return ops
}

// access returns "token", "optional" or "public".
func (op operation) access() string {
	bearer, empty := false, len(op.Security) == 0
	for _, s := range op.Security {
		_, b := s["bearerAuth"]
		bearer = bearer || b
		empty = empty || len(s) == 0
	}
	switch {
	case bearer && !empty:
		return "token"
	case bearer:
		return "optional"
	default:
		return "public"
	}
}

var pathParameter = regexp.MustCompile(`\{[^}]+\}`)

// TestNFRSEC03_AccessFollowsContract calls every operation of the contract without a token
// and with every role (verification plan, section 3.5). An operation that is not
// implemented yet answers 404 to a call without a token and is skipped.
func TestNFRSEC03_AccessFollowsContract(t *testing.T) {
	a := newAPI(t)
	tokens := map[string]string{}
	for _, role := range []string{user.RoleStudent, user.RoleAuthor, user.RoleAdministrator} {
		tokens[role] = authtest.Bearer(t, a.jwt, a.addUser(t, role), role)
	}
	call := func(op operation, authorization string) (status int, code string) {
		path := "/api/v1" + pathParameter.ReplaceAllString(op.path, "00000000-0000-0000-0000-000000000000")
		req := httptest.NewRequest(op.method, path, nil)
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, req)
		if rec.Code >= 400 {
			code = errorCode(t, rec)
		}
		return rec.Code, code
	}

	checked := 0
	for _, op := range readOperations(t) {
		t.Run(op.method+" "+op.path, func(t *testing.T) {
			status, code := call(op, "")
			if op.access() != "token" {
				if code == "unauthorized" || code == "forbidden" {
					t.Errorf("a guest gets %d %s", status, code)
				}
				if status, _ := call(op, "Bearer wrong"); op.access() == "optional" && status != http.StatusUnauthorized {
					t.Errorf("an invalid token gets %d, want 401", status)
				}
				return
			}
			if status == http.StatusNotFound {
				t.Skip("not implemented yet")
			}
			checked++
			if status != http.StatusUnauthorized || code != "unauthorized" {
				t.Errorf("without a token: %d %s, want 401 unauthorized", status, code)
			}
			for role, token := range tokens {
				status, code := call(op, token)
				allowed := slices.Contains(op.Roles, role)
				if refused := status == http.StatusForbidden && code == "forbidden"; refused == allowed {
					t.Errorf("role %s: %d %s, but x-roles are %v", role, status, code, op.Roles)
				}
			}
		})
	}
	if checked < 17 {
		t.Errorf("only %d operations with a token were checked", checked)
	}
}
