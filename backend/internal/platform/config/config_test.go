package config

import (
	"strings"
	"testing"
)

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
	}
}

func TestLoadReadsAllVariables(t *testing.T) {
	cfg, err := load(lookupFrom(validEnv()))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := Config{
		App:      App{Env: "development", Port: 8080},
		Postgres: Postgres{Host: "localhost", Port: 5432, DB: "serpinedu", User: "serpinedu", Password: "change_me"},
		S3: S3{Endpoint: "http://storage:9000", PublicURL: "http://localhost:9000", AccessKey: "access",
			SecretKey: "secret", Bucket: "serpinedu-media", Region: "us-east-1"},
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

	cfg, err := load(lookupFrom(env))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.App.Env != EnvDevelopment || cfg.App.Port != 8080 || cfg.Postgres.Port != 5432 {
		t.Errorf("defaults not applied: %+v", cfg)
	}
}

func TestLoadReportsEveryMissingRequiredVariable(t *testing.T) {
	env := validEnv()
	delete(env, "POSTGRES_HOST")
	env["POSTGRES_PASSWORD"] = ""

	_, err := load(lookupFrom(env))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, key := range []string{"POSTGRES_HOST", "POSTGRES_PASSWORD"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error %q does not mention %s", err, key)
		}
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := map[string]string{
		"APP_PORT":      "eighty",
		"POSTGRES_PORT": "70000",
		"APP_ENV":       "staging",
	}
	for key, value := range tests {
		t.Run(key, func(t *testing.T) {
			env := validEnv()
			env[key] = value
			if _, err := load(lookupFrom(env)); err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("expected an error about %s, got %v", key, err)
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
