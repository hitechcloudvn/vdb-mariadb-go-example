// Package config reads settings from VDB_* environment variables.
// Connection values come from the vDB MariaDB customer portal.
package config

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Config holds the server and database settings.
type Config struct {
	Addr            string
	DBHost          string
	DBPort          int
	DBUser          string
	DBPassword      string
	DBName          string
	DBSSLCA         string // CA certificate path; when set, TLS is required and verified
	MaxOpenConns    int
	ConnectTimeout  time.Duration
	QueryTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// Load builds a Config from a lookup function (os.LookupEnv in production).
func Load(lookup func(string) (string, bool)) (Config, error) {
	get := func(name, fallback string) string {
		if v, ok := lookup(name); ok && v != "" {
			return v
		}
		return fallback
	}
	var errs []error
	required := func(name string) string {
		v := get(name, "")
		if v == "" {
			errs = append(errs, fmt.Errorf("%s is required", name))
		}
		return v
	}
	integer := func(name string, fallback, lo, hi int) int {
		raw := get(name, "")
		if raw == "" {
			return fallback
		}
		v, err := strconv.Atoi(raw)
		if err != nil || v < lo || v > hi {
			errs = append(errs, fmt.Errorf("%s must be an integer between %d and %d, got %q", name, lo, hi, raw))
			return fallback
		}
		return v
	}
	duration := func(name string, fallback time.Duration) time.Duration {
		raw := get(name, "")
		if raw == "" {
			return fallback
		}
		v, err := time.ParseDuration(raw)
		if err != nil || v <= 0 {
			errs = append(errs, fmt.Errorf("%s must be a positive duration like 5s, got %q", name, raw))
			return fallback
		}
		return v
	}

	cfg := Config{
		Addr:            get("ADDR", ":8080"),
		DBHost:          required("VDB_HOST"),
		DBPort:          integer("VDB_PORT", 3306, 1, 65535),
		DBUser:          required("VDB_USER"),
		DBPassword:      required("VDB_PASSWORD"),
		DBName:          required("VDB_DATABASE"),
		DBSSLCA:         get("VDB_SSL_CA", ""),
		MaxOpenConns:    integer("VDB_POOL_SIZE", 10, 1, 500),
		ConnectTimeout:  duration("VDB_CONNECT_TIMEOUT", 5*time.Second),
		QueryTimeout:    duration("VDB_QUERY_TIMEOUT", 10*time.Second),
		ShutdownTimeout: duration("SHUTDOWN_TIMEOUT", 15*time.Second),
	}
	return cfg, errors.Join(errs...)
}
