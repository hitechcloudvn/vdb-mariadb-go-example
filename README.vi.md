<p align="center"><img src="docs/presentation/images/banner-vi.png" alt="API ghi chú viết bằng Go trên vDB MariaDB: Chỉ thư viện chuẩn và một driver MySQL: TLS có kiểm tra, timeout, migration và tắt êm"></p>

# API ghi chú viết bằng Go trên vDB MariaDB

[English](README.md) · **Tiếng Việt**

Một dịch vụ HTTP nhỏ cho lập trình viên Go kết nối tới HiTechCloud vDB MariaDB. Mã chỉ dùng `net/http`, `database/sql` và [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) nên phần làm việc với database dễ đọc và dễ chép lại. Ví dụ minh hoạ đăng ký TLS, timeout truy vấn, giới hạn pool, migration nhúng và tắt êm. Cần Go 1.25 trở lên, và Docker cho database cục bộ.

> Dự án độc lập của HiTechCloud. Không phải sản phẩm chính thức của, và không được MariaDB Foundation hay MariaDB plc bảo trợ. MariaDB là nhãn hiệu của MariaDB plc / MariaDB Foundation.

**Showcase**: [tính năng, luồng xử lý, thành phần](docs/presentation/SHOWCASE.vi.md) · **Bài giới thiệu**: [PowerPoint](docs/presentation/vdb-mariadb-go-example-vi.pptx), [PDF](docs/presentation/vdb-mariadb-go-example-vi.pdf)

<p align="center"><img src="docs/presentation/images/features-vi.png" alt="Nên chép lại những gì: TLS có kiểm tra; Timeout ở mọi nơi; Cấu hình pool; Migration nhúng; Tắt êm; Tìm kiếm tiếng Việt"></p>

## Cách hoạt động

<p align="center"><img src="docs/presentation/images/flow-vi.png" alt="Đọc cấu hình → Kết nối → Migration → Phục vụ → Dừng"></p>

## Chi tiết phần database

* **Đăng ký TLS**: `mysql.RegisterTLSConfig` với `tls.Config` chỉ tin CA của vDB và kiểm tra tên máy chủ
  (`ServerName`).
* **Timeout bằng context** cho mọi truy vấn, cùng timeout đọc/ghi của máy chủ HTTP.
* **Cấu hình pool**: số kết nối mở/rảnh tối đa và thời gian sống tối đa để nhận failover.
* **Migration nhúng** (`embed.FS`) chạy khi khởi động dưới `GET_LOCK`, nhiều instance khởi động cùng lúc
  vẫn an toàn.
* **Tắt êm** khi nhận SIGINT/SIGTERM: ngừng nhận request, xử lý xong request đang chạy, đóng pool.
* `GET /health` trả phiên bản, giao thức TLS và thống kê pool; tìm kiếm toàn văn tiếng Việt.

## Chạy nhanh

Cần Go 1.25+, Docker và OpenSSL cho cơ sở dữ liệu cục bộ.

```bash
scripts/gen-certs.sh certs                    # CA dùng một lần, hiệu lực 2 ngày
export VDB_PASSWORD=<local-password> DB_ROOT_PASSWORD=<local-root-password>
scripts/start-mariadb.sh 11.4                 # hoặc 10.11 / 11.8
export VDB_HOST=127.0.0.1 VDB_USER=app VDB_DATABASE=notes VDB_SSL_CA=$PWD/certs/ca.pem
go run ./cmd/server                           # :8080, tự chạy migration
curl -s localhost:8080/health
curl -s -XPOST localhost:8080/notes -d '{"title":"Nấu phở bò","body":"Mua bánh phở"}'
curl -s 'localhost:8080/notes?q=phở'
go test ./...                                 # integration test chạy khi có VDB_HOST
```

## Kết nối tới vDB MariaDB

Đặt các giá trị lấy từ [cổng khách hàng](https://my.hitechcloud.vn) (xem [`.env.example`](.env.example)):

```bash
export VDB_HOST=<your-vdb-host> VDB_PORT=3306 VDB_USER=<user> VDB_PASSWORD=<password> \
       VDB_DATABASE=notes VDB_SSL_CA=/path/to/vdb-ca.pem
```

Tuỳ chọn: `ADDR` (`:8080`), `VDB_POOL_SIZE` (10), `VDB_CONNECT_TIMEOUT` (`5s`), `VDB_QUERY_TIMEOUT`
(`10s`), `SHUTDOWN_TIMEOUT` (`15s`).

## API

| Route | |
|---|---|
| `GET /health` | `{"status":"ok","version","tls","pool"}` hoặc `503 {"status":"error"}` |
| `GET /notes?q=` | liệt kê hoặc tìm kiếm toàn văn |
| `POST /notes` | `{"title","body"}` → `201`; `422` khi dữ liệu không hợp lệ |
| `PATCH /notes/{id}` | `{"done": true}` |

## Tìm kiếm tiếng Việt: collation làm gì

`utf8mb4_uca1400_vietnamese_ai_ci` bỏ qua dấu thanh và hoa thường nhưng coi `ă â đ ê ô ơ ư` là chữ cái
riêng: `ha nôi` tìm ra `Hà Nội`, `NGUYÊN THI HĂNG` tìm ra `Nguyễn Thị Hằng`, `pho` **không** tìm ra `phở`.
Muốn tìm hoàn toàn không dấu, dùng `utf8mb4_uca1400_ai_ci` cho cột đó. Âm tiết hai chữ cần
`innodb_ft_min_token_size=2` (trên vDB MariaDB, liên hệ bộ phận hỗ trợ để đặt). Integration test khẳng
định đúng các quy tắc này.

## Cấu trúc

| Đường dẫn | Nội dung |
|---|---|
| `cmd/server` | ghép nối, máy chủ HTTP, tắt êm |
| `internal/config` | đọc `VDB_*`, gom mọi lỗi |
| `internal/database` | đăng ký TLS, pool, migration nhúng |
| `internal/notes` | store (truy vấn có timeout) và HTTP handler |

## Liên quan

* [vdb-mariadb-snippets](https://github.com/hitechcloudvn/vdb-mariadb-snippets): mã kết nối bằng tám ngôn ngữ
* [vdb-mariadb-workshop](https://github.com/hitechcloudvn/vdb-mariadb-workshop): bài thực hành
* Công cụ AI chính thức của MariaDB (MCP và plugin cho agent): [mariadb/ai-plugins](https://github.com/mariadb/ai-plugins)

## CI

[![CI](https://github.com/hitechcloudvn/vdb-mariadb-go-example/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/vdb-mariadb-go-example/actions/workflows/ci.yml)

CI chạy `gofmt`, `go vet`, `staticcheck` và unit test, sau đó integration test (`-race`) và kiểm tra
khởi động/thăm dò/SIGTERM của máy chủ trên **MariaDB 10.11, 11.4 và 11.8 chỉ nhận TLS** (các bản LTS
vDB MariaDB cung cấp).

## Giấy phép

[Apache-2.0](LICENSE) © 2026 HiTechCloud

## Tài liệu dự án

[Giấy phép](LICENSE) · [Chính sách bảo mật](SECURITY.md) · [Đóng góp](CONTRIBUTING.md) · [Quy tắc ứng xử](CODE_OF_CONDUCT.md) · [Hỗ trợ](SUPPORT.md) · [Nhật ký thay đổi](CHANGELOG.md)
