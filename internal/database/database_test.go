package database

import (
	"testing"
	"time"

	"github.com/hitechcloudvn/vdb-mariadb-go-example/internal/config"
)

func TestDriverConfig(t *testing.T) {
	cfg := config.Config{DBHost: "db.example.test", DBPort: 3307, DBUser: "app", DBPassword: "unit-test-only",
		DBName: "notes", ConnectTimeout: 3 * time.Second, QueryTimeout: 10 * time.Second}
	dc := DriverConfig(cfg)
	if dc.Addr != "db.example.test:3307" || dc.Timeout != 3*time.Second || !dc.ParseTime {
		t.Fatalf("unexpected driver config: %+v", dc)
	}
	if dc.Collation != "utf8mb4_general_ci" {
		t.Errorf("connection must use utf8mb4, got %q", dc.Collation)
	}
	// Params become SET statements on the server; nothing may be sent that MariaDB rejects.
	if len(dc.Params) != 0 {
		t.Errorf("unexpected session params %v", dc.Params)
	}
	if dc.TLSConfig != "" {
		t.Errorf("TLS is only registered by Open when a CA is configured")
	}
}

func TestTLSConfigRejectsMissingCA(t *testing.T) {
	if _, err := TLSConfig("/nonexistent/ca.pem", "db.example.test"); err == nil {
		t.Fatal("expected an error for a missing CA file")
	}
}
