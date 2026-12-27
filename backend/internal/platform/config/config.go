// Package config reads the settings of the API and the worker from environment variables
// (NFR-SEC-06). The variables are listed in .env.example; no secret has a default value.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// Environments accepted in APP_ENV.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
	EnvTest        = "test"
)

// Config holds the settings that are used by the programs now. Variables of later
// modules (JWT, SMTP) are added here by the tasks that use them.
type Config struct {
	App      App
	Postgres Postgres
	S3       S3
}

// App holds the settings of the application itself.
type App struct {
	Env  string
	Port int
}

// Postgres holds the settings of the database connection.
type Postgres struct {
	Host     string
	Port     int
	DB       string
	User     string
	Password string
}

// S3 holds the settings of the object storage (ADR-0005, ADR-0010).
type S3 struct {
	// Endpoint is the address the programs use, for example http://storage:9000 inside Docker.
	Endpoint string
	// PublicURL is the address the browser uses for the same storage, for example
	// http://localhost:9000; public files such as covers are linked with it (ADR-0011).
	PublicURL string
	AccessKey string
	SecretKey string
	Bucket    string
	// Region is required by the S3 API; a single local server accepts any value.
	Region string
}

// Load reads the configuration from the environment.
func Load() (Config, error) {
	return load(os.LookupEnv)
}

// load reads the configuration with the given lookup function, so tests do not depend on
// the real environment.
func load(lookup func(string) (string, bool)) (Config, error) {
	r := reader{lookup: lookup}

	cfg := Config{
		App: App{
			Env:  r.stringOr("APP_ENV", EnvDevelopment),
			Port: r.portOr("APP_PORT", 8080),
		},
		Postgres: Postgres{
			Host:     r.required("POSTGRES_HOST"),
			Port:     r.portOr("POSTGRES_PORT", 5432),
			DB:       r.required("POSTGRES_DB"),
			User:     r.required("POSTGRES_USER"),
			Password: r.required("POSTGRES_PASSWORD"),
		},
		S3: S3{
			Endpoint:  r.required("S3_ENDPOINT"),
			AccessKey: r.required("S3_ACCESS_KEY"),
			SecretKey: r.required("S3_SECRET_KEY"),
			Bucket:    r.required("S3_BUCKET"),
			Region:    r.stringOr("S3_REGION", "us-east-1"),
		},
	}
	// Without S3_PUBLIC_URL the browser uses the same address as the programs, which is
	// right when the API runs on this computer (make run).
	cfg.S3.PublicURL = r.stringOr("S3_PUBLIC_URL", cfg.S3.Endpoint)

	switch cfg.App.Env {
	case EnvDevelopment, EnvProduction, EnvTest:
	default:
		r.errs = append(r.errs, fmt.Errorf("APP_ENV: unknown value %q", cfg.App.Env))
	}

	if err := errors.Join(r.errs...); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}

type reader struct {
	lookup func(string) (string, bool)
	errs   []error
}

func (r *reader) value(key string) (string, bool) {
	v, ok := r.lookup(key)
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

func (r *reader) required(key string) string {
	v, ok := r.value(key)
	if !ok {
		r.errs = append(r.errs, fmt.Errorf("%s is not set", key))
	}
	return v
}

func (r *reader) stringOr(key, def string) string {
	if v, ok := r.value(key); ok {
		return v
	}
	return def
}

func (r *reader) portOr(key string, def int) int {
	v, ok := r.value(key)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 || n > 65535 {
		r.errs = append(r.errs, fmt.Errorf("%s: %q is not a valid port", key, v))
		return def
	}
	return n
}
