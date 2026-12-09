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
// modules (JWT, S3, SMTP) are added here by the tasks that use them.
type Config struct {
	App      App
	Postgres Postgres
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
	}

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
