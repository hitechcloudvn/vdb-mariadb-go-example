// Package database opens the vDB MariaDB connection pool and applies embedded migrations.
package database

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/hitechcloudvn/vdb-mariadb-go-example/internal/config"
)

//go:embed migrations/*.sql
var migrations embed.FS

const tlsConfigName = "vdb"

// TLSConfig trusts only the CA in caFile and verifies that the server certificate matches host.
func TLSConfig(caFile, host string) (*tls.Config, error) {
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("read CA: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return nil, errors.New("no PEM certificate found in " + caFile)
	}
	return &tls.Config{RootCAs: roots, ServerName: host, MinVersion: tls.VersionTLS12}, nil
}

// DriverConfig builds the go-sql-driver/mysql configuration for cfg.
func DriverConfig(cfg config.Config) *mysql.Config {
	dc := mysql.NewConfig()
	dc.Net = "tcp"
	dc.Addr = net.JoinHostPort(cfg.DBHost, strconv.Itoa(cfg.DBPort))
	dc.User = cfg.DBUser
	dc.Passwd = cfg.DBPassword
	dc.DBName = cfg.DBName
	dc.Timeout = cfg.ConnectTimeout
	dc.ReadTimeout = cfg.QueryTimeout + 5*time.Second // network safety net; queries use contexts
	dc.WriteTimeout = cfg.QueryTimeout + 5*time.Second
	dc.ParseTime = true
	dc.Loc = time.UTC
	dc.Collation = "utf8mb4_general_ci" // utf8mb4 connection; tables keep their own collation
	return dc
}

// Open creates the pool. With cfg.DBSSLCA set, it registers a verifying TLS config and uses it.
func Open(ctx context.Context, cfg config.Config) (*sql.DB, error) {
	dc := DriverConfig(cfg)
	if cfg.DBSSLCA != "" {
		tc, err := TLSConfig(cfg.DBSSLCA, cfg.DBHost)
		if err != nil {
			return nil, err
		}
		if err := mysql.RegisterTLSConfig(tlsConfigName, tc); err != nil {
			return nil, err
		}
		dc.TLSConfig = tlsConfigName
	}
	connector, err := mysql.NewConnector(dc)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxOpenConns / 2)
	db.SetConnMaxLifetime(5 * time.Minute) // recycle so a failover is picked up
	db.SetConnMaxIdleTime(time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect: %w", err)
	}
	return db, nil
}

// Migrate applies embedded migrations once each, in name order, under a server-side lock so
// that several instances starting together do not race. It returns the names it applied.
func Migrate(ctx context.Context, db *sql.DB) ([]string, error) {
	conn, err := db.Conn(ctx) // GET_LOCK is per connection
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		name VARCHAR(255) PRIMARY KEY,
		applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return nil, err
	}
	var got sql.NullInt64
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK('schema_migrations', 30)").Scan(&got); err != nil {
		return nil, err
	}
	if got.Int64 != 1 {
		return nil, errors.New("could not acquire the migration lock")
	}
	defer func() {
		_, _ = conn.ExecContext(context.WithoutCancel(ctx), "SELECT RELEASE_LOCK('schema_migrations')")
	}()

	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var applied []string
	for _, path := range names {
		name := strings.TrimPrefix(path, "migrations/")
		var exists int
		err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name = ?", name).Scan(&exists)
		if err != nil {
			return applied, err
		}
		if exists > 0 {
			continue
		}
		body, err := migrations.ReadFile(path)
		if err != nil {
			return applied, err
		}
		// DDL commits implicitly in MariaDB, so each file holds statements separated by ";\n".
		for _, stmt := range strings.Split(string(body), ";\n") {
			if strings.TrimSpace(stmt) == "" {
				continue
			}
			if _, err := conn.ExecContext(ctx, stmt); err != nil {
				return applied, fmt.Errorf("%s: %w", name, err)
			}
		}
		if _, err := conn.ExecContext(ctx, "INSERT INTO schema_migrations (name) VALUES (?)", name); err != nil {
			return applied, err
		}
		applied = append(applied, name)
	}
	return applied, nil
}
