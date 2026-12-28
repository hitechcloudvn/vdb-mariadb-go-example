package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

var base = map[string]string{
	"VDB_HOST":     "db.example.test",
	"VDB_USER":     "app",
	"VDB_PASSWORD": "unit-test-only",
	"VDB_DATABASE": "notes",
}

func with(extra map[string]string) map[string]string {
	m := map[string]string{}
	for k, v := range base {
		m[k] = v
	}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(env(base))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" || cfg.DBPort != 3306 || cfg.MaxOpenConns != 10 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.ConnectTimeout != 5*time.Second || cfg.QueryTimeout != 10*time.Second {
		t.Fatalf("unexpected timeouts: %+v", cfg)
	}
}

func TestOverrides(t *testing.T) {
	cfg, err := Load(env(with(map[string]string{"VDB_PORT": "3307", "VDB_QUERY_TIMEOUT": "2s", "VDB_SSL_CA": "/ca.pem"})))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBPort != 3307 || cfg.QueryTimeout != 2*time.Second || cfg.DBSSLCA != "/ca.pem" {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
}

func TestErrorsAreCollected(t *testing.T) {
	_, err := Load(env(map[string]string{"VDB_PORT": "70000", "VDB_QUERY_TIMEOUT": "soon"}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"VDB_HOST is required", "VDB_PASSWORD is required", "VDB_PORT must be", "VDB_QUERY_TIMEOUT must be"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}
