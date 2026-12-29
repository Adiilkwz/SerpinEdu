package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/authtest"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

// adminRoutes are all routes of the moderation; in the contract each has security
// [bearerAuth] and x-roles [administrator].
var adminRoutes = []struct{ method, path string }{
	{http.MethodGet, "/admin/courses"},
	{http.MethodGet, "/admin/courses/" + anyID},
	{http.MethodPost, "/admin/courses/" + anyID + "/moderation"},
}

func TestNFRSEC03_AdminRoutesNeedTheAdministratorRole(t *testing.T) {
	a := newAPI(t)
	for _, r := range adminRoutes {
		t.Run("no token "+r.method+" "+r.path, func(t *testing.T) {
			rec := a.send(r.method, r.path, "{}", "")
			if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthorized" {
				t.Errorf("status %d (%s), want 401 unauthorized", rec.Code, rec.Body)
			}
		})
	}
	for _, role := range []string{user.RoleStudent, user.RoleAuthor} {
		bearer := authtest.Bearer(t, a.jwt, a.addUser(t, role), role)
		for _, r := range adminRoutes {
			t.Run(role+" "+r.method+" "+r.path, func(t *testing.T) {
				rec := a.send(r.method, r.path, "{}", bearer)
				if rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
					t.Errorf("status %d (%s), want 403 forbidden", rec.Code, rec.Body)
				}
			})
		}
	}
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("the response is not JSON: %v (%s)", err, rec.Body)
	}
	return v
}

// expect fails the test if the response does not have the status.
func expect(t *testing.T, step string, rec *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("%s: status %d, want %d (%s)", step, rec.Code, status, rec.Body)
	}
	return decodeJSON(t, rec)
}

// The whole path of FR-AUT-07 and FR-ADM-01: submit, reject with a comment, correct,
// submit again, approve; the course appears in the catalog only after the approval.
func TestFRADM01_RejectThenApprove(t *testing.T) {
	a := newAPI(t)
	authorID := a.addUser(t, user.RoleAuthor)
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, authorID, user.RoleAuthor))
	c.fill(t)
	expect(t, "submit", c.submit(), http.StatusOK)
	admin := authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAdministrator), user.RoleAdministrator)
	moderate := func(body string) *httptest.ResponseRecorder {
		return a.send(http.MethodPost, "/admin/courses/"+c.id+"/moderation", body, admin)
	}
	catalogTotal := func() float64 {
		return expect(t, "catalog", a.get("/courses", ""), http.StatusOK)["total"].(float64)
	}

	queue := expect(t, "queue", a.send(http.MethodGet, "/admin/courses", "", admin), http.StatusOK)
	items := queue["items"].([]any)
	if queue["total"].(float64) != 1 || len(items) != 1 {
		t.Fatalf("queue %v, want one course", queue)
	}
	item := items[0].(map[string]any)
	author := item["author"].(map[string]any)
	if item["id"] != c.id || item["title"] != "Go basics" || item["category"] != "programming" ||
		author["id"] != authorID || author["name"] != "Test User" {
		t.Errorf("queue item %v", item)
	}
	review := expect(t, "review", a.send(http.MethodGet, "/admin/courses/"+c.id, "", admin), http.StatusOK)
	if review["status"] != "pending_review" || len(review["modules"].([]any)) != 1 {
		t.Errorf("review course %v", review)
	}
	if n := catalogTotal(); n != 0 {
		t.Errorf("catalog has %v courses before the approval, want 0", n)
	}

	// A rejection needs a comment.
	rec := moderate(`{"decision":"reject"}`)
	if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
		t.Errorf("reject without comment: status %d (%s), want 400", rec.Code, rec.Body)
	}
	rejected := expect(t, "reject", moderate(`{"decision":"reject","comment":"Add a second lesson."}`), http.StatusOK)
	if rejected["status"] != "rejected" || rejected["comment"] != "Add a second lesson." ||
		rejected["course_id"] != c.id || rejected["moderated_at"] == nil {
		t.Errorf("reject result %v", rejected)
	}

	// The author sees the comment, may correct the course and submit it again.
	own := expect(t, "author course", a.send(http.MethodGet, "/author/courses/"+c.id, "", c.bearer), http.StatusOK)
	if own["status"] != "rejected" || own["moderation_comment"] != "Add a second lesson." {
		t.Errorf("rejected course %v %v", own["status"], own["moderation_comment"])
	}
	expect(t, "correct", a.send(http.MethodPatch, "/author/courses/"+c.id, `{"title":"Go basics, part 1"}`, c.bearer),
		http.StatusOK)
	expect(t, "submit again", c.submit(), http.StatusOK)
	own = expect(t, "author course", a.send(http.MethodGet, "/author/courses/"+c.id, "", c.bearer), http.StatusOK)
	if own["status"] != "pending_review" || own["moderation_comment"] != nil {
		t.Errorf("resubmitted course %v %v, want pending_review without a comment", own["status"], own["moderation_comment"])
	}

	approved := expect(t, "approve", moderate(`{"decision":"approve"}`), http.StatusOK)
	if approved["status"] != "published" || approved["comment"] != nil {
		t.Errorf("approve result %v", approved)
	}
	if n := catalogTotal(); n != 1 {
		t.Errorf("catalog has %v courses after the approval, want 1", n)
	}

	// A published course cannot be moderated again.
	rec = moderate(`{"decision":"reject","comment":"Too late."}`)
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "course_not_pending_review" {
		t.Errorf("moderate published: status %d (%s), want 409 course_not_pending_review", rec.Code, rec.Body)
	}

	var decisions int
	var published bool
	err := a.pool.QueryRow(context.Background(), `
		SELECT (SELECT count(*) FROM moderation_decisions WHERE course_id = $1),
		       (SELECT published_at IS NOT NULL FROM courses WHERE id = $1)`, c.id).Scan(&decisions, &published)
	if err != nil {
		t.Fatalf("read history: %v", err)
	}
	if decisions != 2 || !published {
		t.Errorf("%d decisions, published_at set %v; want 2 and true", decisions, published)
	}
}

func TestFRADM01_DecisionOnADraftOrAnUnknownCourse(t *testing.T) {
	a := newAPI(t)
	c := newCourse(t, a, authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAuthor), user.RoleAuthor))
	admin := authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAdministrator), user.RoleAdministrator)

	tests := map[string]struct {
		courseID string
		status   int
		code     string
	}{
		"draft":        {c.id, http.StatusConflict, "course_not_pending_review"},
		"unknown":      {anyID, http.StatusNotFound, "not_found"},
		"malformed ID": {"123", http.StatusNotFound, "not_found"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rec := a.send(http.MethodPost, "/admin/courses/"+tc.courseID+"/moderation", `{"decision":"approve"}`, admin)
			if rec.Code != tc.status || errorCode(t, rec) != tc.code {
				t.Errorf("status %d (%s), want %d %s", rec.Code, rec.Body, tc.status, tc.code)
			}
		})
	}
}

func TestFRADM01_QueueChecksItsParameters(t *testing.T) {
	a := newAPI(t)
	admin := authtest.Bearer(t, a.jwt, a.addUser(t, user.RoleAdministrator), user.RoleAdministrator)
	for _, query := range []string{"?status=published", "?page=0", "?page_size=101", "?page=x"} {
		rec := a.send(http.MethodGet, "/admin/courses"+query, "", admin)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("%s: status %d (%s), want 400 validation_error", query, rec.Code, rec.Body)
		}
	}
	page := expect(t, "empty queue", a.send(http.MethodGet, "/admin/courses?page=2&page_size=5", "", admin), http.StatusOK)
	if page["total"].(float64) != 0 || len(page["items"].([]any)) != 0 || page["page"].(float64) != 2 {
		t.Errorf("empty queue %v", page)
	}
}
