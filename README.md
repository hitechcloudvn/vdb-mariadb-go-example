<p align="center"><img src="docs/presentation/images/banner-en.png" alt="Go notes API on vDB MariaDB: Standard library plus one MySQL driver: verified TLS, timeouts, migrations and clean shutdown"></p>

# Go notes API on vDB MariaDB

**English** · [Tiếng Việt](README.vi.md)

A small HTTP service for Go developers who connect to HiTechCloud vDB MariaDB. It uses only `net/http`, `database/sql` and [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql), so the database code is easy to read and copy. It shows TLS registration, query timeouts, pool limits, embedded migrations and graceful shutdown. Needs Go 1.25 or later, and Docker for the local database.

> Independent project by HiTechCloud. Not an official product of, and not endorsed by, the MariaDB Foundation or MariaDB plc. MariaDB is a trademark of MariaDB plc / MariaDB Foundation.

**Showcase**: [features, flow, components](docs/presentation/SHOWCASE.md) · **Overview deck**: [PowerPoint](docs/presentation/vdb-mariadb-go-example-en.pptx), [PDF](docs/presentation/vdb-mariadb-go-example-en.pdf)

<p align="center"><img src="docs/presentation/images/features-en.png" alt="What to copy from this example: Verified TLS; Timeouts everywhere; Pool settings; Embedded migrations; Graceful shutdown; Vietnamese search"></p>

## How it works

<p align="center"><img src="docs/presentation/images/flow-en.png" alt="Load settings → Connect → Migrate → Serve → Stop"></p>

## Database details

* **TLS registration**: `mysql.RegisterTLSConfig` with a `tls.Config` that trusts only the vDB CA
  and checks the host name (`ServerName`).
* **Context timeouts** on every query, plus server read/write timeouts.
* **Pool settings**: max open/idle connections and a max lifetime so a failover is picked up.
* **Embedded migrations** (`embed.FS`) applied at start-up under `GET_LOCK`, so several instances
  can start together.
* **Graceful shutdown** on SIGINT/SIGTERM: stop accepting, finish in-flight requests, close the pool.
* `GET /health` with version, TLS protocol and pool stats; Vietnamese full-text search.

## Quick start

Requires Go 1.25+, Docker and OpenSSL for the local database.

```bash
scripts/gen-certs.sh certs                    # throwaway CA, valid 2 days
export VDB_PASSWORD=<local-password> DB_ROOT_PASSWORD=<local-root-password>
scripts/start-mariadb.sh 11.4                 # or 10.11 / 11.8
export VDB_HOST=127.0.0.1 VDB_USER=app VDB_DATABASE=notes VDB_SSL_CA=$PWD/certs/ca.pem
go run ./cmd/server                           # :8080, applies migrations
curl -s localhost:8080/health
curl -s -XPOST localhost:8080/notes -d '{"title":"Nấu phở bò","body":"Mua bánh phở"}'
curl -s 'localhost:8080/notes?q=phở'
go test ./...                                 # integration tests run when VDB_HOST is set
```

## Connect to vDB MariaDB

Set the values from the [customer portal](https://my.hitechcloud.vn) (see [`.env.example`](.env.example)):

```bash
export VDB_HOST=<your-vdb-host> VDB_PORT=3306 VDB_USER=<user> VDB_PASSWORD=<password> \
       VDB_DATABASE=notes VDB_SSL_CA=/path/to/vdb-ca.pem
```

Optional: `ADDR` (`:8080`), `VDB_POOL_SIZE` (10), `VDB_CONNECT_TIMEOUT` (`5s`), `VDB_QUERY_TIMEOUT`
(`10s`), `SHUTDOWN_TIMEOUT` (`15s`).

## API

| Route | |
|---|---|
| `GET /health` | `{"status":"ok","version","tls","pool"}` or `503 {"status":"error"}` |
| `GET /notes?q=` | list or full-text search |
| `POST /notes` | `{"title","body"}` → `201`; `422` on invalid input |
| `PATCH /notes/{id}` | `{"done": true}` |

## Vietnamese search: what the collation does

`utf8mb4_uca1400_vietnamese_ai_ci` ignores tone marks and case but keeps `ă â đ ê ô ơ ư` as separate
letters: `ha nôi` finds `Hà Nội`, `NGUYÊN THI HĂNG` finds `Nguyễn Thị Hằng`, `pho` does **not** find
`phở`. For fully mark-free search use `utf8mb4_uca1400_ai_ci` on that column. Two-letter syllables
need `innodb_ft_min_token_size=2` (on vDB MariaDB, ask support to set it). The integration tests pin
these rules down.

## Layout

| Path | What |
|---|---|
| `cmd/server` | wiring, HTTP server, graceful shutdown |
| `internal/config` | `VDB_*` parsing with collected errors |
| `internal/database` | TLS registration, pool, embedded migrations |
| `internal/notes` | store (queries with timeouts) and HTTP handlers |

## Related

* [vdb-mariadb-snippets](https://github.com/hitechcloudvn/vdb-mariadb-snippets): connection code in eight languages
* [vdb-mariadb-workshop](https://github.com/hitechcloudvn/vdb-mariadb-workshop): hands-on labs
* Official MariaDB AI tooling (MCP and agent plugins): [mariadb/ai-plugins](https://github.com/mariadb/ai-plugins)

## CI

[![CI](https://github.com/hitechcloudvn/vdb-mariadb-go-example/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/vdb-mariadb-go-example/actions/workflows/ci.yml)

CI runs `gofmt`, `go vet`, `staticcheck` and unit tests, then integration tests (`-race`) and a
start/probe/SIGTERM check of the server against **TLS-only MariaDB 10.11, 11.4 and 11.8** (the LTS
versions vDB MariaDB offers).

## License

[Apache-2.0](LICENSE) © 2026 HiTechCloud

## Project documents

[License](LICENSE) · [Security policy](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md) · [Changelog](CHANGELOG.md)
