<p align="center"><img src="images/banner-vi.png" alt="API ghi chú viết bằng Go trên vDB MariaDB"></p>

# Showcase: API ghi chú viết bằng Go trên vDB MariaDB

[English](SHOWCASE.md) · **Tiếng Việt** · [Về README](../../README.vi.md)

Chỉ thư viện chuẩn và một driver MySQL: TLS có kiểm tra, timeout, migration và tắt êm.

Tải về: [PowerPoint](vdb-mariadb-go-example-vi.pptx) · [PDF](vdb-mariadb-go-example-vi.pdf)

## Dịch vụ nhỏ, nguyên tắc database thật

| Trước đây | Với dự án này |
| --- | --- |
| Driver có mã hoá nhưng chấp nhận mọi chứng chỉ | RegisterTLSConfig chỉ tin CA của vDB và kiểm tra ServerName |
| Một truy vấn chậm giữ request suốt nhiều phút | Truy vấn nào cũng có timeout bằng context, máy chủ HTTP cũng vậy |
| Hai instance khởi động cùng lúc, migration chạy hai lần | Migration chạy dưới GET_LOCK, mỗi lúc chỉ một instance |

## Nên chép lại những gì

<img src="images/features-vi.png" alt="TLS có kiểm tra; Timeout ở mọi nơi; Cấu hình pool; Migration nhúng; Tắt êm; Tìm kiếm tiếng Việt">

## Từ lúc khởi động đến lúc tắt

<img src="images/flow-vi.png" alt="Đọc cấu hình → Kết nối → Migration → Phục vụ → Dừng">

## Mã được chia thế nào

| Thành phần | Nhiệm vụ |
| --- | --- |
| cmd/server | Ghép các phần, máy chủ HTTP và tắt êm |
| internal/config | Đọc biến môi trường, gom mọi lỗi |
| internal/database | Đăng ký TLS, pool và migration |
| internal/notes | Store có timeout và các HTTP handler |
| scripts/ | CA dùng một lần và MariaDB cục bộ chỉ nhận TLS |

## Chạy và gọi API

1. Tạo chứng chỉ và bật MariaDB bằng hai script
2. Đặt các biến VDB_* rồi chạy ./cmd/server
3. Gọi /health và /notes bằng curl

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

## Các giới hạn cần biết

- **Không định tuyến replica.** Mọi truy vấn dùng một máy chủ. Ví dụ FastAPI và Next.js có phần tách đọc/ghi
- **Chưa có đăng nhập.** Hãy thêm xác thực trước khi mở dịch vụ ra ngoài
- **Âm tiết ngắn.** Từ hai chữ cái cần innodb_ft_min_token_size=2. Trên vDB hãy nhờ hỗ trợ đặt giúp

## Xem trước bài giới thiệu

[<img src="images/deck-vi.png" alt="Xem trước bài giới thiệu">](vdb-mariadb-go-example-vi.pdf)
