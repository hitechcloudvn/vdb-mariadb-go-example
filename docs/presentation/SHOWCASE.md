<p align="center"><img src="images/banner-en.png" alt="Go notes API on vDB MariaDB"></p>

# Go notes API on vDB MariaDB: showcase

**English** · [Tiếng Việt](SHOWCASE.vi.md) · [Back to README](../../README.md)

Standard library plus one MySQL driver: verified TLS, timeouts, migrations and clean shutdown.

Download: [PowerPoint](vdb-mariadb-go-example-en.pptx) · [PDF](vdb-mariadb-go-example-en.pdf)

## Small service, real database rules

| Before | With this project |
| --- | --- |
| The driver encrypts but accepts any certificate | RegisterTLSConfig trusts only the vDB CA and checks ServerName |
| One slow query blocks a request for minutes | A context timeout on every query, plus server read and write timeouts |
| Two instances start together and migrate twice | Migrations run under GET_LOCK, one instance at a time |

## What to copy from this example

<img src="images/features-en.png" alt="Verified TLS; Timeouts everywhere; Pool settings; Embedded migrations; Graceful shutdown; Vietnamese search">

## From start-up to shutdown

<img src="images/flow-en.png" alt="Load settings → Connect → Migrate → Serve → Stop">

## How the code is organised

| Part | What it does |
| --- | --- |
| cmd/server | Wiring, HTTP server and shutdown |
| internal/config | Environment parsing with collected errors |
| internal/database | TLS registration, pool and migrations |
| internal/notes | Store with timeouts, and the HTTP handlers |
| scripts/ | Throwaway CA and local TLS-only MariaDB |

## Run and call the API

1. Create certificates and start MariaDB with the two scripts
2. Export the VDB_* variables and run ./cmd/server
3. Call /health and /notes with curl

```bash
scripts/gen-certs.sh certs
export VDB_PASSWORD=<local> DB_ROOT_PASSWORD=<local-root>
scripts/start-mariadb.sh 11.4
export VDB_HOST=127.0.0.1 VDB_USER=app VDB_DATABASE=notes
export VDB_SSL_CA=$PWD/certs/ca.pem

go run ./cmd/server
curl -s localhost:8080/health
curl -s -XPOST localhost:8080/notes -d '{"title":"Nấu phở bò"}'
curl -s 'localhost:8080/notes?q=phở'
```

## Know these limits

- **No read-replica routing.** All queries use one host. The FastAPI and Next.js examples show the split
- **No authentication.** Add login before you expose the service
- **Short syllables.** Two-letter words need innodb_ft_min_token_size=2. On vDB, ask support to set it

## Deck preview

[<img src="images/deck-en.png" alt="Deck preview">](vdb-mariadb-go-example-en.pdf)
