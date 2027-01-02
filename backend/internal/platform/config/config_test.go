package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

const testJWTSecret = "a-test-secret-of-32-characters!!"

func lookupFrom(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := env[key]
		return v, ok
	}
}

func validEnv() map[string]string {
	return map[string]string{
		"APP_ENV":           "development",
		"APP_PORT":          "8080",
		"POSTGRES_HOST":     "localhost",
		"POSTGRES_PORT":     "5432",
		"POSTGRES_DB":       "serpinedu",
		"POSTGRES_USER":     "serpinedu",
		"POSTGRES_PASSWORD": "change_me",
		"S3_ENDPOINT":       "http://storage:9000",
		"S3_PUBLIC_URL":     "http://localhost:9000",
		"S3_ACCESS_KEY":     "access",
		"S3_SECRET_KEY":     "secret",
		"S3_BUCKET":         "serpinedu-media",
		"JWT_SECRET":        testJWTSecret,
		"JWT_ACCESS_TTL":    "10m",
		"JWT_REFRESH_TTL":   "24h",
		"APP_BASE_URL":      "http://localhost:3000/",
		"SMTP_HOST":         "mailpit",
		"SMTP_PORT":         "1025",
		"SMTP_FROM":         "no-reply@serpinedu.local",
	}
}

func TestLoadReadsAllVariables(t *testing.T) {
	cfg, err := load(lookupFrom(validEnv()))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := Config{
		App:      App{Env: "development", Port: 8080, BaseURL: "http://localhost:3000"},
		Postgres: Postgres{Host: "localhost", Port: 5432, DB: "serpinedu", User: "serpinedu", Password: "change_me"},
		S3: S3{Endpoint: "http://storage:9000", PublicURL: "http://localhost:9000", AccessKey: "access",
			SecretKey: "secret", Bucket: "serpinedu-media", Region: "us-east-1"},
		JWT:  JWT{Secret: testJWTSecret, AccessTTL: 10 * time.Minute, RefreshTTL: 24 * time.Hour},
		SMTP: SMTP{Host: "mailpit", Port: 1025, From: "no-reply@serpinedu.local"},
	}
	if cfg != want {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadUsesDefaults(t *testing.T) {
	env := validEnv()
	delete(env, "APP_ENV")
	delete(env, "APP_PORT")
	delete(env, "POSTGRES_PORT")
	delete(env, "JWT_ACCESS_TTL")
	delete(env, "JWT_REFRESH_TTL")

	cfg, err := load(lookupFrom(env))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.App.Env != EnvDevelopment || cfg.App.Port != 8080 || cfg.Postgres.Port != 5432 ||
		cfg.JWT.AccessTTL != 15*time.Minute || cfg.JWT.RefreshTTL != 720*time.Hour {
		t.Errorf("defaults not applied: %+v", cfg)
	}
}

func TestLoadReportsEveryMissingRequiredVariable(t *testing.T) {
	env := validEnv()
	delete(env, "POSTGRES_HOST")
	env["POSTGRES_PASSWORD"] = ""
	delete(env, "JWT_SECRET")

	_, err := load(lookupFrom(env))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, key := range []string{"POSTGRES_HOST", "POSTGRES_PASSWORD", "JWT_SECRET"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error %q does not mention %s", err, key)
		}
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := []struct{ key, value string }{
		{"APP_PORT", "eighty"},
		{"POSTGRES_PORT", "70000"},
		{"APP_ENV", "staging"},
		{"JWT_SECRET", "only-31-characters-are-too-few!"},
		{"JWT_ACCESS_TTL", "15"},
		{"JWT_ACCESS_TTL", "0s"},
		{"JWT_ACCESS_TTL", "-5m"},
		{"JWT_ACCESS_TTL", "16m"},
		{"JWT_REFRESH_TTL", "30d"},
		{"JWT_REFRESH_TTL", "721h"},
		{"APP_BASE_URL", "localhost:3000"},
		{"APP_BASE_URL", "http://"},
		{"SMTP_PORT", "0"},
	}
	for _, tt := range tests {
		t.Run(tt.key+"="+tt.value, func(t *testing.T) {
			env := validEnv()
			env[tt.key] = tt.value
			if _, err := load(lookupFrom(env)); err == nil || !strings.Contains(err.Error(), tt.key) {
				t.Errorf("expected an error about %s, got %v", tt.key, err)
			}
		})
	}
}

func TestLoadUsesTheEndpointAsPublicURLByDefault(t *testing.T) {
	env := validEnv()
	delete(env, "S3_PUBLIC_URL")
	delete(env, "S3_REGION")

	cfg, err := load(lookupFrom(env))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.S3.PublicURL != "http://storage:9000" || cfg.S3.Region != "us-east-1" {
		t.Errorf("defaults not applied: %+v", cfg.S3)
	}
}

func TestLoadRequiresTheStorageSettings(t *testing.T) {
	env := validEnv()
	for _, key := range []string{"S3_ENDPOINT", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_BUCKET"} {
		delete(env, key)
	}
	_, err := load(lookupFrom(env))
	for _, key := range []string{"S3_ENDPOINT", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_BUCKET"} {
		if err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("error %v does not mention %s", err, key)
		}
	}
}

func TestLoadDoesNotPrintJWTSecret(t *testing.T) {
	env := validEnv()
	env["JWT_SECRET"] = "short-secret"

	_, err := load(lookupFrom(env))
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), "short-secret") {
		t.Errorf("the error contains the secret: %v", err)
	}
}

func TestLoadAcceptsExampleJWTSecretOnlyOutsideProduction(t *testing.T) {
	env := validEnv()
	env["JWT_SECRET"] = exampleJWTSecret

	if _, err := load(lookupFrom(env)); err != nil {
		t.Errorf("development: %v", err)
	}
	env["APP_ENV"] = EnvProduction
	if _, err := load(lookupFrom(env)); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("production: expected an error about JWT_SECRET, got %v", err)
	}
}

// The check in production works only while the constant equals the value in .env.example.
func TestExampleJWTSecretMatchesEnvExample(t *testing.T) {
	data, err := os.ReadFile("../../../../.env.example")
	if err != nil {
		t.Fatalf("read .env.example: %v", err)
	}
	// Git on Windows may check the file out with CRLF line endings.
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.Contains(text, "\nJWT_SECRET="+exampleJWTSecret+"\n") {
		t.Error("JWT_SECRET in .env.example differs from exampleJWTSecret")
	}
}
