# GoFilm

Dự án này được chỉnh sửa từ [ProudMuBai/GoFilm](https://github.com/ProudMuBai/GoFilm).

## Triển khai dự án

1. Cài đặt Docker Engine và plugin Docker Compose trên máy chủ, sau đó đặt tệp [docker-compose.yml](./docker-compose.yml) vào thư mục triển khai.
2. Tạo tệp `.env` trong cùng thư mục, điền mật khẩu cơ sở dữ liệu và một mật khẩu Redis riêng biệt. Ở lần triển khai đầu tiên, bạn có thể dùng lệnh `openssl rand -hex 32` để tạo riêng từng mật khẩu.

   ```dotenv
   POSTGRES_PASSWORD=thay_bang_mat_khau_co_so_du_lieu_thuc_te
   REDIS_PASSWORD=thay_bang_mat_khau_rieng_biet_va_du_dai
   # REDIS_MAXMEMORY=64mb
   # REDIS_MEMORY_LIMIT=128m
   # APP_PORT=3601
   # GOFILM_IMAGE=ghcr.io/seqcrafter/gofilm:latest
   ```

3. Sau khi image được phát hành, chạy các lệnh sau trong thư mục triển khai:

   ```bash
   docker compose pull
   docker compose up -d --wait
   ```

Compose khởi chạy `app`, PostgreSQL và Redis chỉ dành cho truy cập nội bộ. Redis chỉ được dùng cho bộ nhớ đệm (cache) dữ liệu nóng công khai có thể tái tạo lại, với giới hạn dữ liệu mặc định là `64mb`, giới hạn bộ nhớ tiến trình mặc định là `128m`, không gắn volume lưu trữ bền vững và áp dụng cơ chế loại bỏ LRU; ứng dụng không phụ thuộc vào trạng thái healthy của Redis để khởi động và sẽ tự động quay về dùng cơ sở dữ liệu khi kết nối bị gián đoạn. Cả Redis lẫn PostgreSQL đều không mở cổng ra máy chủ (host). Dịch vụ Go trực tiếp phục vụ frontend và `/api`; cổng ứng dụng mặc định chỉ gắn vào `127.0.0.1:3601` trên máy chủ và có thể điều chỉnh thông qua biến `APP_PORT`.

Thêm cấu hình site vào tệp cấu hình Caddy hiện có trên máy chủ để proxy toàn bộ yêu cầu tới app, không cần cấu hình riêng cho tài nguyên frontend hay `/api`:

```caddyfile
film.example.com {
    encode zstd gzip
    reverse_proxy 127.0.0.1:3601
}
```

Trỏ tên miền về máy chủ và mở cổng 80, 443 mà Caddy trên máy chủ sử dụng; chứng chỉ HTTPS do Caddy trên máy chủ quản lý. Tệp [Caddyfile](./Caddyfile) chỉ là ví dụ cấu hình cho máy chủ, không được đóng gói vào image ứng dụng. Nếu thay đổi `APP_PORT`, bạn cần cập nhật cổng proxy tương ứng. Nếu bản thân Caddy đang chạy trong một container khác, bạn không thể dùng `127.0.0.1` bên trong container đó để truy cập app, mà cần kết nối nó vào mạng Docker của app và proxy tới `app:3601`.

Sau lần khởi động đầu tiên, truy cập `/admin/login`, đăng nhập bằng tài khoản mặc định `admin` và mật khẩu `admin` rồi đổi mật khẩu. Trong mục "Thu thập phim" (影视采集), cấu hình ánh xạ danh mục, bật nguồn thu thập và thực hiện thu thập để bổ sung dữ liệu vào kho phim.

Nếu muốn thêm xác minh người thật (CAPTCHA) cho đăng ký trên frontend, sau khi thêm trang web trong [Cloudflare Turnstile](https://dash.cloudflare.com/?to=/:account/turnstile), hãy điền Site Key (khóa trang web) và Secret Key (khóa bí mật) vào mục "Cấu hình trang" (站点配置) trong trang quản trị; để trống đồng thời cả hai mục sẽ tắt tính năng này, và khi chưa cấu hình thì API đăng ký sẽ không thực hiện xác minh.

Khi cập nhật, lặp lại bước 3. Các bản triển khai hiện có tiếp tục giữ nguyên tên dự án Compose và mật khẩu cơ sở dữ liệu để sử dụng lại các volume dữ liệu cũ. Khi di chuyển từ phiên bản cũ, bạn bắt buộc phải dùng image ứng dụng đã được xây dựng lại và phát hành sau lần thay đổi này (image cũ không hỗ trợ cấu trúc mới), cấu hình xong Caddy trên máy chủ, rồi mới chạy `docker compose up -d --wait --remove-orphans` để dọn dẹp container Caddy cũ của Compose; không được dùng `docker compose down -v`, nếu không toàn bộ cơ sở dữ liệu và dữ liệu tải lên sẽ bị xóa. Trước khi khởi động Caddy trên máy chủ, hãy đảm bảo container Caddy cũ đã giải phóng cổng 80 và 443.

Image được phát hành thông qua [GitHub Actions](./.github/workflows/publish-image.yml), hỗ trợ Linux AMD64 và ARM64. Push lên nhánh `main` sẽ cập nhật thẻ `latest`, còn push thẻ dạng `v*` sẽ phát hành phiên bản tương ứng. Bạn có thể dùng `GOFILM_IMAGE` để chỉ định phiên bản hoặc image từ repository khác. Với image riêng tư (private), cần đăng nhập `ghcr.io` trên máy chủ trước bằng thông tin xác thực có quyền `read:packages`.

## Các thay đổi chính so với bản gốc (upstream)

- Làm lại frontend và trang quản trị Vue bằng các component và giao diện (theme) tự xây dựng; tổ chức lại mục nổi bật trên trang chủ, bảng xếp hạng, chuyên đề và bộ lọc kho phim.
- Chuyển cơ sở dữ liệu sang dùng PostgreSQL ở môi trường production và SQLite khi phát triển cục bộ; Redis (tùy chọn) chỉ lưu bộ nhớ đệm dữ liệu nóng công khai có giới hạn bộ nhớ, không thay thế cơ sở dữ liệu.
- Tích hợp nguồn thu thập tài nguyên và trình phát từ Juliang (巨量), bổ sung đăng ký tài khoản, lịch sử xem, yêu thích và bình luận theo từng tập.
- Dịch vụ Go trực tiếp phục vụ frontend và `/api`, phát hành image qua GitHub Container Registry; Docker Compose chỉ quản lý app và PostgreSQL, còn reverse proxy do máy chủ tự cấu hình.