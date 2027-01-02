package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/database"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/mailer"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/queue"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/user"
)

const registration = `{"name":"Test Student","email":"student@example.com","password":"` + testPassword + `","interface_language":"en","time_zone":"Asia/Almaty"}`

// mailbox receives the emails of the worker instead of an SMTP server.
type mailbox struct {
	emails []mailer.Message
	err    error
}

func (m *mailbox) Send(_ context.Context, msg mailer.Message) error {
	if m.err != nil {
		return m.err
	}
	m.emails = append(m.emails, msg)
	return nil
}

// runJobs runs the worker until no job is due.
func (a *api) runJobs(t *testing.T, box *mailbox) {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	w := queue.NewWorker(a.pool, logger)
	auth.HandleJobs(w, auth.JobDeps{
		DB: a.pool, Tx: database.NewTransactor(a.pool), Users: user.New(a.pool, logger),
		Mailer: box, BaseURL: "http://localhost:3000",
	})
	for {
		found, err := w.ProcessNext(context.Background())
		if err != nil {
			t.Fatalf("ProcessNext: %v", err)
		}
		if !found {
			return
		}
	}
}

func (a *api) exec(t *testing.T, sql string) {
	t.Helper()
	if _, err := a.pool.Exec(context.Background(), sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (a *api) count(t *testing.T, table string) int {
	t.Helper()
	var n int
	if err := a.pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func (a *api) postAs(path, accessToken string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1"+path, nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

func (a *api) confirmed(t *testing.T, accessToken string) bool {
	t.Helper()
	var me struct {
		EmailConfirmed bool `json:"email_confirmed"`
	}
	if err := json.Unmarshal(a.get("/me", "Bearer "+accessToken).Body.Bytes(), &me); err != nil {
		t.Fatalf("GET /me: %v", err)
	}
	return me.EmailConfirmed
}

var linkPattern = regexp.MustCompile(`http://localhost:3000/(en|ru)/confirm-email\?token=(\S+)`)

func linkToken(t *testing.T, msg mailer.Message) (locale, token string) {
	t.Helper()
	m := linkPattern.FindStringSubmatch(msg.Text)
	if m == nil {
		t.Fatalf("no confirmation link in the email: %s", msg.Text)
	}
	token, err := url.QueryUnescape(m[2])
	if err != nil {
		t.Fatalf("token in the link: %v", err)
	}
	return m[1], token
}

func (a *api) confirm(token string) *httptest.ResponseRecorder {
	return a.post("/auth/confirm-email", `{"token":"`+token+`"}`)
}

func (a *api) register(t *testing.T) {
	t.Helper()
	if rec := a.post("/auth/register", registration); rec.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", rec.Code, rec.Body)
	}
}

func TestFRACC01_FRACC02_RegisterAndConfirmEmail(t *testing.T) {
	a, box := newAPI(t), &mailbox{}

	rec := a.post("/auth/register", registration)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	var got struct {
		User    map[string]any `json:"user"`
		Message string         `json:"message"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("the response is not JSON: %v", err)
	}
	if len(got.User) != 5 || got.User["name"] != "Test Student" || got.User["email"] != "student@example.com" ||
		got.User["role"] != "student" || got.User["email_confirmed"] != false || got.Message != "Confirmation link sent to student@example.com" {
		t.Errorf("response %+v", got)
	}

	accessToken, _ := a.logIn(t, user.RoleStudent)
	if a.confirmed(t, accessToken) {
		t.Error("the email is confirmed before the link was opened")
	}

	a.runJobs(t, box)
	if len(box.emails) != 1 || box.emails[0].To != "student@example.com" {
		t.Fatalf("emails %+v, want one to the student", box.emails)
	}
	locale, token := linkToken(t, box.emails[0])
	if locale != "en" || !strings.Contains(box.emails[0].Text, "Hello, Test Student!") {
		t.Errorf("email %+v is not in English", box.emails[0])
	}
	for _, sql := range []string{
		"SELECT count(*) FROM email_tokens WHERE token_hash = $1",
		"SELECT count(*) FROM jobs WHERE strpos(payload::text, $1) > 0",
	} {
		var n int
		if err := a.pool.QueryRow(context.Background(), sql, token).Scan(&n); err != nil || n != 0 {
			t.Errorf("the token itself is stored in the database: %s: %d, %v", sql, n, err)
		}
	}

	if rec := a.confirm(token); rec.Code != http.StatusNoContent {
		t.Fatalf("confirm: %d %s", rec.Code, rec.Body)
	}
	if !a.confirmed(t, accessToken) {
		t.Error("the email is not confirmed")
	}
	wantError(t, a.confirm(token), http.StatusBadRequest, "invalid_or_expired_token")
	wantError(t, a.postAs("/auth/confirm-email/resend", accessToken), http.StatusConflict, "email_already_confirmed")
}

func TestFRACC06_RegistrationStoresLanguageAndTimeZone(t *testing.T) {
	a, box := newAPI(t), &mailbox{}
	body := strings.NewReplacer(`"en"`, `"ru"`, "Asia/Almaty", "America/New_York").Replace(registration)
	if rec := a.post("/auth/register", body); rec.Code != http.StatusCreated {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	accessToken, _ := a.logIn(t, user.RoleStudent)
	me := a.get("/me", "Bearer "+accessToken).Body.String()
	if !strings.Contains(me, `"interface_language":"ru"`) || !strings.Contains(me, `"time_zone":"America/New_York"`) {
		t.Errorf("GET /me: %s", me)
	}

	a.runJobs(t, box)
	if locale, _ := linkToken(t, box.emails[0]); locale != "ru" || !strings.Contains(box.emails[0].Text, "Здравствуйте, Test Student!") {
		t.Errorf("email %+v is not in Russian", box.emails[0])
	}
}

func TestFRACC01_RegisterErrors(t *testing.T) {
	a := newAPI(t)
	a.register(t)

	wantError(t, a.post("/auth/register", strings.Replace(registration, "student@", "STUDENT@", 1)),
		http.StatusConflict, "email_already_registered")
	short := a.post("/auth/register", strings.Replace(registration, testPassword, "1234567", 1))
	wantError(t, short, http.StatusBadRequest, "validation_error")
	if !strings.Contains(short.Body.String(), `{"field":"password","code":"too_short"}`) {
		t.Errorf("details: %s", short.Body)
	}
	wantError(t, a.post("/auth/register", "{"), http.StatusBadRequest, "validation_error")
	wantError(t, a.post("/auth/confirm-email", "{}"), http.StatusBadRequest, "validation_error")
	if users, jobs := a.count(t, "users"), a.count(t, "jobs"); users != 1 || jobs != 1 {
		t.Errorf("%d users and %d jobs, want one of each", users, jobs)
	}
}

func TestParallelRegistrationsWithOneEmailCreateOneAccount(t *testing.T) {
	a := newAPI(t)
	const requests = 6
	codes := make([]int, requests)
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() { codes[i] = a.post("/auth/register", registration).Code })
	}
	wg.Wait()
	created := 0
	for _, code := range codes {
		if code == http.StatusCreated {
			created++
		} else if code != http.StatusConflict {
			t.Errorf("status %d", code)
		}
	}
	if created != 1 || a.count(t, "users") != 1 || a.count(t, "jobs") != 1 {
		t.Errorf("%d registrations succeeded, %d users, %d jobs", created, a.count(t, "users"), a.count(t, "jobs"))
	}
}

func TestRegistrationIsRolledBackWithoutEmailJob(t *testing.T) {
	a := newAPI(t)
	a.exec(t, "ALTER TABLE jobs ADD CONSTRAINT broken CHECK (false)")
	wantError(t, a.post("/auth/register", registration), http.StatusInternalServerError, "internal_error")
	if n := a.count(t, "users"); n != 0 {
		t.Errorf("%d users without a confirmation email", n)
	}
}

func TestFRACC02_ExpiredLink(t *testing.T) {
	a, box := newAPI(t), &mailbox{}
	a.register(t)
	a.runJobs(t, box)
	_, token := linkToken(t, box.emails[0])

	var hours float64
	if err := a.pool.QueryRow(context.Background(),
		"SELECT extract(epoch FROM expires_at - created_at)::float8 / 3600 FROM email_tokens").Scan(&hours); err != nil || hours < 23.9 || hours > 24.1 {
		t.Errorf("the link works for %v hours, %v; want 24", hours, err)
	}
	a.exec(t, "UPDATE email_tokens SET expires_at = now() - interval '1 second'")
	wantError(t, a.confirm(token), http.StatusBadRequest, "invalid_or_expired_token")
	wantError(t, a.confirm("unknown"), http.StatusBadRequest, "invalid_or_expired_token")
}

func TestFRACC02_ResendConfirmation(t *testing.T) {
	a, box := newAPI(t), &mailbox{}
	a.register(t)
	a.runJobs(t, box)
	accessToken, _ := a.logIn(t, user.RoleStudent)

	early := a.postAs("/auth/confirm-email/resend", accessToken)
	wantError(t, early, http.StatusTooManyRequests, "too_many_requests")
	if s, err := strconv.Atoi(early.Header().Get("Retry-After")); err != nil || s < 1 || s > 60 {
		t.Errorf("Retry-After %q", early.Header().Get("Retry-After"))
	}

	a.exec(t, "UPDATE jobs SET created_at = now() - interval '61 seconds'")
	if rec := a.postAs("/auth/confirm-email/resend", accessToken); rec.Code != http.StatusAccepted {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	a.runJobs(t, box)
	if len(box.emails) != 2 {
		t.Fatalf("%d emails, want 2", len(box.emails))
	}
	_, first := linkToken(t, box.emails[0])
	_, second := linkToken(t, box.emails[1])
	wantError(t, a.confirm(first), http.StatusBadRequest, "invalid_or_expired_token")
	if rec := a.confirm(second); rec.Code != http.StatusNoContent {
		t.Errorf("the new link: %d %s", rec.Code, rec.Body)
	}
}

func TestEmailIsSentAfterMailServerRecovers(t *testing.T) {
	a, box := newAPI(t), &mailbox{err: errors.New("mail server is down")}
	a.register(t)
	a.runJobs(t, box)

	box.err = nil
	a.runJobs(t, box)
	if len(box.emails) != 0 {
		t.Fatal("the job was tried again without a pause")
	}
	a.exec(t, "UPDATE jobs SET run_at = now()")
	a.runJobs(t, box)
	if len(box.emails) != 1 {
		t.Fatalf("%d emails, want 1", len(box.emails))
	}
	if _, token := linkToken(t, box.emails[0]); a.confirm(token).Code != http.StatusNoContent {
		t.Error("the link of the second attempt does not work")
	}
}
