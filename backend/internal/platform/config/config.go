// Package config reads the settings of the API and the worker from environment variables
// (NFR-SEC-06). The variables are listed in .env.example; no secret has a default value.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Environments accepted in APP_ENV.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
	EnvTest        = "test"
)

const (
	// minJWTSecretLength is the length of a SHA-256 hash in bytes. RFC 7518, section 3.2,
	// requires a key of at least this size for HS256.
	minJWTSecretLength = 32
	// exampleJWTSecret is the placeholder from .env.example. It is public, so anyone could
	// sign tokens with it; it is refused in production.
	exampleJWTSecret = "change_me_to_a_long_random_string"
	// maxAccessTTL is the lifetime of an access token required by NFR-SEC-02.
	maxAccessTTL = 15 * time.Minute
	// maxRefreshTTL is the lifetime of a refresh token required by NFR-SEC-02.
	maxRefreshTTL = 30 * 24 * time.Hour
)

// Config holds the settings of the API and the worker.
type Config struct {
	App      App
	Postgres Postgres
	S3       S3
	JWT      JWT
	SMTP     SMTP
}

// App holds the settings of the application itself.
type App struct {
	Env  string
	Port int
	// BaseURL is the address of the web application; links in emails start with it.
	BaseURL string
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

// JWT holds the settings of the access and refresh tokens (NFR-SEC-02).
type JWT struct {
	// Secret signs the tokens. Anyone who knows it can act as any user.
	Secret string
	// AccessTTL is the lifetime of an access token.
	AccessTTL time.Duration
	// RefreshTTL is the lifetime of a refresh token.
	RefreshTTL time.Duration
}

// SMTP holds the settings of the outgoing email.
type SMTP struct {
	Host string
	Port int
	From string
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
			Env:     r.stringOr("APP_ENV", EnvDevelopment),
			Port:    r.portOr("APP_PORT", 8080),
			BaseURL: r.requiredURL("APP_BASE_URL"),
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
		JWT: JWT{
			Secret:     r.required("JWT_SECRET"),
			AccessTTL:  r.durationOr("JWT_ACCESS_TTL", maxAccessTTL),
			RefreshTTL: r.durationOr("JWT_REFRESH_TTL", maxRefreshTTL),
		},
		SMTP: SMTP{
			Host: r.required("SMTP_HOST"),
			Port: r.portOr("SMTP_PORT", 25),
			From: r.required("SMTP_FROM"),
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

	// The messages do not contain the value: it is a secret and errors are logged.
	if cfg.JWT.Secret != "" && len(cfg.JWT.Secret) < minJWTSecretLength {
		r.errs = append(r.errs, fmt.Errorf("JWT_SECRET: must be at least %d characters long", minJWTSecretLength))
	}
	if cfg.App.Env == EnvProduction && cfg.JWT.Secret == exampleJWTSecret {
		r.errs = append(r.errs, errors.New("JWT_SECRET: the value from .env.example must not be used in production"))
	}
	if cfg.JWT.AccessTTL > maxAccessTTL {
		r.errs = append(r.errs, fmt.Errorf("JWT_ACCESS_TTL: must be at most %s (NFR-SEC-02)", maxAccessTTL))
	}
	if cfg.JWT.RefreshTTL > maxRefreshTTL {
		r.errs = append(r.errs, fmt.Errorf("JWT_REFRESH_TTL: must be at most %s (NFR-SEC-02)", maxRefreshTTL))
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

// requiredURL reads an http or https address and removes a slash at its end.
func (r *reader) requiredURL(key string) string {
	v := r.required(key)
	if v == "" {
		return ""
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		r.errs = append(r.errs, fmt.Errorf("%s: %q is not an http or https address", key, v))
	}
	return strings.TrimRight(v, "/")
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

func (r *reader) durationOr(key string, def time.Duration) time.Duration {
	v, ok := r.value(key)
	if !ok {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		r.errs = append(r.errs, fmt.Errorf("%s: %q is not a valid duration, for example 15m", key, v))
		return def
	}
	return d
}
