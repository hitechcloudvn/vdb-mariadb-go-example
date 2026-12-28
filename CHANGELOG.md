# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- Go notes API on vDB MariaDB: net/http + database/sql + go-sql-driver/mysql, verifying TLS
  config, context timeouts, embedded migrations under GET_LOCK, graceful shutdown, `/health`.
- gofmt, go vet, staticcheck, unit tests; integration tests against TLS-only MariaDB 10.11,
  11.4 and 11.8 in CI.
