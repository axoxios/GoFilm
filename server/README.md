# Film Server

## Giới thiệu

- `server` là phần backend của dự án này, cung cấp toàn bộ các giao diện API dưới đường dẫn `/api` cho trang người dùng (frontend) và trang quản trị, đồng thời chịu trách nhiệm thu thập tài nguyên phim ảnh và cập nhật định kỳ.
- Ý tưởng triển khai:
  - Sử dụng `gocolly` để gửi yêu cầu tới các trang tài nguyên phim công khai, chuẩn hóa dữ liệu về cùng một định dạng thống nhất rồi ghi trực tiếp vào cơ sở dữ liệu (trang chính thực hiện upsert theo `mid`, trang phụ thực hiện upsert theo `(sid, mid)`).
  - Sử dụng `gorm` để truy cập cơ sở dữ liệu: chạy cục bộ mặc định dùng `sqlite` (driver thuần Go, có thể biên dịch với `CGO_ENABLED=0`, dùng ngay qua tệp), khi triển khai dùng `postgres`, cùng một bộ mô hình sẽ tự động tạo bảng khi khởi động.
  - Các cấu hình bền vững như cấu hình trang, nguồn thu thập, tác vụ định kỳ được lưu trong bảng `sys_config`; Redis (tùy chọn) chỉ được dùng cho bộ nhớ đệm (cache) dữ liệu nóng công khai có thể tái tạo lại, không lưu thông tin xác thực và không phải là thành phần phụ thuộc khi khởi động.
  - Sử dụng `gin` để cung cấp dịch vụ web; khi triển khai sẽ đồng thời phục vụ các tệp build của frontend và thực hiện fallback định tuyến chế độ history.
- Các thư viện phụ thuộc chính (phiên bản căn cứ theo `go.mod`):

```text
[github.com/gin-gonic/gin](https://github.com/gin-gonic/gin)        framework dịch vụ web
[github.com/gocolly/colly/v2](https://github.com/gocolly/colly/v2)     framework crawler, thu thập tài nguyên phim công khai
[github.com/robfig/cron/v3](https://github.com/robfig/cron/v3)       tác vụ định kỳ (cron job)
[github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt/v5)    chứng thực đăng nhập trang quản trị
gorm.io/gorm                    ORM
[github.com/glebarez/sqlite](https://github.com/glebarez/sqlite)      driver sqlite (thuần Go, dựa trên modernc)
gorm.io/driver/postgres         driver postgres (pgx)
```

## Cấu trúc dự án

- `config`        Các mục cấu hình: đọc biến môi trường (`Env()`), hằng số tên bảng và key của `sys_config`, cấu hình bảo mật
- `controller`    Bộ điều khiển xử lý yêu cầu (phân tích tham số và trả về phản hồi)
- `logic`         Logic nghiệp vụ
- `model`         Mô hình dữ liệu và tương tác với cơ sở dữ liệu
  - `collect`     Cấu trúc dữ liệu gốc từ trang thu thập
  - `system`      Các bảng dữ liệu của hệ thống và đối tượng phản hồi (VO)
- `plugin`        Tập hợp các plugin và công cụ tiện ích
  - `SystemInit`  Tạo bảng và khởi tạo dữ liệu mặc định khi khởi động (cấu hình trang, quản trị viên, carousel...)
  - `common`      Công cụ dùng chung (chuyển đổi dữ liệu, tham số, tiện ích chuỗi/tệp/yêu cầu)
  - `db`          Kết nối cơ sở dữ liệu (hỗ trợ cả hai driver sqlite / postgres) và hàm `TruncateTable` có thể dùng chung
  - `middleware`  Middleware xử lý CORS, xác thực JWT và xử lý XML
  - `spider`      Logic cốt lõi của quá trình thu thập dữ liệu và tác vụ định kỳ
- `router`        Đăng ký tuyến đường (route) và phục vụ tài nguyên tĩnh của frontend

```text
server
├─ config
│  ├─ DataConfig.go          Biến môi trường và hằng số
│  ├─ PrivideConfig.go
│  └─ SecurityConfig.go
├─ controller                CollectController / CronController / FileController / FilmController
│                            IndexController / ManageController / SpiderController / UserController
├─ logic                     Logic nghiệp vụ tương ứng 1-1 với controller
├─ model
│  ├─ collect                FilmDetail.go / FilmList.go
│  └─ system                 Categories / CollectRecord / CollectSource / Crontab / FileUpload / Jwt
│                            KV(sys_config) / Manage / Movies / Response / Search / SearchTag
│                            Topic / User / VirtualObject
├─ plugin
│  ├─ SystemInit             DatabaseInIt.go / SpiderInit.go / WebSiteInit.go
│  ├─ common                 conver / param / util
│  ├─ db                     db.go
│  ├─ cache                  Bộ nhớ đệm Redis tùy chọn cho dữ liệu nóng công khai, hỗ trợ TTL, hủy hiệu lực và dự phòng khi lỗi
│  ├─ middleware             Cors.go / HandleJwt.go / HandleXml.go
│  └─ spider                 Spider.go / SpiderCore.go / SpiderCron.go
├─ router
│  └─ router.go
├─ go.mod
├─ go.sum
├─ main.go
└─ README.md
```

## Cách khởi động

### Chạy cục bộ (không phụ thuộc dịch vụ ngoài, sqlite)

Kiểm thử cục bộ mặc định sử dụng sqlite, không cần cài đặt bất kỳ hệ quản trị cơ sở dữ liệu nào, dùng trực tiếp tệp dữ liệu:

```bash
cd server
# Mặc định DB_DRIVER=sqlite, DB_DSN=./data/gofilm.db
go run ./main.go
```

Các biến môi trường thường dùng:

| Biến | Mô tả | Giá trị mặc định |
| --- | --- | --- |
| DB_DRIVER | Loại cơ sở dữ liệu, `sqlite` \| `postgres` | sqlite |
| DB_DSN | Đường dẫn tệp sqlite hoặc chuỗi kết nối postgres, cũng có thể dùng `DATABASE_URL` | ./data/gofilm.db |
| PORT | Cổng lắng nghe | 3601 |
| STATIC_DIR | Thư mục chứa tệp build của frontend (khi máy chủ tự phục vụ frontend) | ./static/web |
| UPLOAD_DIR | Thư mục tải lên và đồng bộ hình ảnh | ./static/upload/gallery |
| DB_LOG | In các câu lệnh SQL được thực thi khi đặt giá trị là `1` | 0 |
| REDIS_URL | Địa chỉ kết nối Redis tùy chọn; bỏ trống để tắt bộ nhớ đệm | Trống (chỉ sử dụng cơ sở dữ liệu) |
| REDIS_PASSWORD | Mật khẩu Redis tùy chọn để ghi đè mật khẩu trong địa chỉ kết nối | Trống |
| REDIS_KEY_PREFIX | Tiền tố tên khóa (key) trong Redis | `gofilm:public:v1` |

Tài khoản mặc định của trang quản trị là `admin` / `admin`, trang đăng nhập quản trị tại `http://127.0.0.1:3600/admin/login`,
trang quản trị tại `http://127.0.0.1:3600/admin` (địa chỉ cũ `/manage/*` tự động chuyển hướng). Sau khi đăng nhập, bạn có thể đổi mật khẩu tại mục "Đổi mật khẩu" trên thanh trên cùng của trang quản trị.
Đường dẫn `/login` và `/register` ở frontend dành cho người dùng thông thường đăng nhập và đăng ký; tài khoản đăng ký có vai trò là `member` và không thể truy cập trang quản trị.

### Triển khai (sử dụng postgres)

Cấu hình tệp `.env` theo [hướng dẫn triển khai ở thư mục gốc của dự án](../README.md#triển-khai-dự-án), sau đó chạy `docker compose pull` và `docker compose up -d --wait`.

Bạn cũng có thể dùng biến môi trường để trỏ tới một phiên bản postgres có sẵn:

```bash
DB_DRIVER=postgres \
DB_DSN="postgres://gofilm:gofilm@127.0.0.1:5432/gofilm?sslmode=disable&TimeZone=Asia/Shanghai" \
go run ./main.go
```

Compose chỉ khởi chạy `app` và PostgreSQL; dịch vụ Go thông qua `STATIC_DIR=/app/static/web` trực tiếp phục vụ frontend và `/api`, mặc định mở ra `127.0.0.1:3601` trên máy chủ (host) để reverse proxy sẵn có trên máy chủ sử dụng. Khi chạy riêng dịch vụ Go, bạn cũng có thể dùng `STATIC_DIR` để chỉ định thư mục build của frontend.

## Giới thiệu thông tin cơ sở dữ liệu

Khi khởi động, `plugin/SystemInit/DatabaseInIt.go` sẽ tự động tạo bảng dựa trên driver hiện tại và có thể chạy lặp lại an toàn. Các chỉ mục (index) được khai báo thông qua thẻ trường (field tag) của gorm.

| Bảng dữ liệu | Mục đích sử dụng |
| --- | --- |
| sys_config | Bảng cấu hình dạng key-value: cây danh mục, cấu hình trang, carousel, danh sách trang thu thập, tác vụ định kỳ, cache trang chủ (hết hạn sau 30 phút) |
| search | Thông tin truy xuất phim, dùng cho tìm kiếm, phân loại, sắp xếp và bảng xếp hạng |
| movie_details | Chi tiết phim từ trang chính (duy nhất theo `mid`) |
| slave_infos | Danh sách phát từ các trang phụ (duy nhất theo `(sid, mid)`) |
| search_tags | Các thẻ lọc như thể loại cốt truyện/khu vực/ngôn ngữ/năm..., trong đó `score` là số lần xuất hiện |
| users | Tài khoản quản trị viên |
| user_tokens | Token đăng nhập đang có hiệu lực (kiểm tra đăng nhập một thiết bị / SSO) |
| files | Thông tin hình ảnh đã tải lên và đồng bộ |
| picture_queue | Hàng đợi hình ảnh chờ đồng bộ về máy cục bộ |
| failure_records | Bản ghi lỗi thu thập dữ liệu để thử lại sau |
| topics | Bộ sưu tập chuyên đề |

> Các trường chính của bảng `search`

| Tên trường | Kiểu dữ liệu | Ý nghĩa trường |
| --- | --- | --- |
| id | bigint | Khóa chính tự tăng |
| created_at | datetime | Thời gian tạo bản ghi |
| updated_at | datetime | Thời gian cập nhật bản ghi |
| deleted_at | datetime | Trường xóa mềm (logical delete) |
| mid | bigint | ID phim |
| cid | bigint | ID danh mục cấp 2 |
| pid | bigint | ID danh mục cấp 1 |
| name | text | Tên phim |
| sub_title | text | Tiêu đề phụ (tên gọi khác của phim) |
| c_name | text | Tên danh mục |
| class_tag | text | Thẻ thể loại / cốt truyện |
| area | text | Khu vực |
| language | text | Ngôn ngữ |
| year | bigint | Năm phát hành |
| initial | text | Chữ cái đầu |
| score | double | Điểm Douban |
| update_stamp | bigint | Dấu thời gian (timestamp) cập nhật phim |
| hits | bigint | Độ phổ biến (số lượt phát) |
| state | text | Trạng thái (Phim chính) |
| remarks | text | Trạng thái cập nhật (Hoàn tất \| xx tập) |
| release_stamp | bigint | Dấu thời gian (timestamp) phát hành |

Tìm kiếm toàn văn sử dụng `LIKE` để khớp với `name` / `sub_title`, cho hành vi nhất quán giữa sqlite và postgres.

## Ví dụ dữ liệu API phía máy chủ

### 1. API trang người dùng (frontend)

#### 1. Thông tin cơ bản về giao diện API

- Toàn bộ API đều được gắn dưới tiền tố `/api`, ví dụ `GET /api/index`.
- Cấu trúc phản hồi:

```text
{
    code: 0|1,		// Thành công | Thất bại
	data: {},	// Nội dung dữ liệu
    msg: "",		// Thông báo
}
```

| Tên | URL | Trang frontend | Phương thức | Tham số |
| --- | :--- | --- | --- | --- |
| Dữ liệu trang chủ | /index | client/src/views/Home.vue | GET | Không có. Trả về `banners` / `trending` / `newArrivals` / `rank` / `topics` / `content` |
| Thông tin cấu hình cơ bản website | /config/basic | components/layout/AppHeader.vue v.v. | GET | Không có |
| Điều hướng danh mục phim | /navCategory | components/layout/AppHeader.vue | GET | Không có |
| Chi tiết phim | /filmDetail | client/src/views/Detail.vue | GET | `id` (int, ID phim) |
| Dữ liệu trang phát phim | /filmPlayInfo | client/src/views/Play.vue | GET | `id` (int, ID phim)<br>`playFrom` (string, ID nguồn phát)<br>`episode` (int, chỉ số tập phim) |
| Tìm kiếm phim (theo tên) | /searchFilm | client/src/views/Search.vue | GET | `keyword` (string, tên phim)<br>`current` (int, số trang) |
| Trang chủ danh mục phim | /filmClassify | client/src/views/Browse.vue | GET | `Pid` (int, ID danh mục cấp 1) |
| Lọc danh mục phim | /filmClassifySearch | client/src/views/Browse.vue | GET | `Pid` (int, ID danh mục cấp 1)<br>`Category` (int, ID danh mục cấp 2)<br>`Plot` / `Area` / `Language` / `Year` (string)<br>`Sort` (string, cách sắp xếp) |
| Bảng xếp hạng độ phổ biến | /rank | client/src/views/Rank.vue | GET | `period` (`week` \| `month`)<br>`current` / `pageSize` |
| Top bảng xếp hạng | /rank/top | client/src/views/Home.vue | GET | `period` (`week` \| `month`)<br>`limit` |
| Danh sách chuyên đề | /topic/list | client/src/views/Topic.vue | GET | Không có |
| Chi tiết chuyên đề | /topic/detail | client/src/views/TopicDetail.vue | GET | `id` (int, ID chuyên đề) |
| Đăng nhập quản trị | /login | client/src/views/manage/AdminLogin.vue | POST | `userName` / `password`, chỉ dành cho vai trò `admin`; thành công sẽ trả token trong header phản hồi `new-token` |
| Đăng nhập người dùng | /user/login | client/src/views/Login.vue | POST | `userName` (tên đăng nhập hoặc email) / `password` |
| Đăng ký người dùng | /user/register | client/src/views/Login.vue | POST | `userName` (3-20 ký tự) / `email` (không bắt buộc) / `password` (6-32 ký tự), đăng nhập ngay sau khi thành công |
| Người dùng hiện tại | /user/info | Thanh trên cùng frontend | GET | Cần đăng nhập, dữ liệu trả về có `role` |
| Đăng xuất | /logout | Thanh trên cùng trang quản trị | GET | Cần đăng nhập |
| Đổi mật khẩu | /changePassword | Thanh trên cùng trang quản trị | POST | `password` / `newPassword`, cần đăng nhập |

### 2. API trang quản trị (backend)

Toàn bộ `/api/manage/*` đều yêu cầu đăng nhập bằng tài khoản quản trị (`role = admin`), người dùng thường sẽ nhận mã lỗi `403`; header yêu cầu phải kèm theo token đăng nhập, khi hết hạn sẽ được cấp mới tự động qua header phản hồi `new-token`. Các trang nằm tại `client/src/views/manage/`.

| Nhóm | Giao diện API | Mô tả |
| --- | --- | --- |
| Cấu hình trang | `GET /config/basic` · `POST /config/basic/update` · `GET /config/basic/reset` | Tên trang, tên miền, Logo, SEO, thông báo trang chủ (`notice`), công tắc bảo trì |
| Áp phích (Banner) | `GET /banner/list` · `GET /banner/find` · `POST /banner/add` · `POST /banner/update` · `GET /banner/del` | Carousel Hero trên trang chủ |
| Chuyên đề | `GET /topic/list` · `GET /topic/find` · `POST /topic/add` · `POST /topic/update` · `GET /topic/del` | Bộ sưu tập chuyên đề |
| Người dùng | `GET /user/info` | Người dùng đang đăng nhập |
| Trang thu thập | `GET /collect/list` · `GET /collect/find` · `POST /collect/test` · `POST /collect/add` · `POST /collect/update` · `POST /collect/change` · `GET /collect/del` · `GET /collect/options` | Quản lý trang nguồn tài nguyên |
| Bản ghi lỗi | `GET /collect/record/list` · `GET /collect/record/retry` · `GET /collect/record/retry/all` · `GET /collect/record/clear/done` · `GET /collect/record/clear/all` | Thử lại các mục thu thập thất bại |
| Tác vụ định kỳ | `GET /cron/list` · `GET /cron/find` · `POST /cron/add` · `POST /cron/update` · `POST /cron/change` · `GET /cron/del` | Tác vụ Cron |
| Thực thi thu thập | `POST /spider/start` · `GET /spider/zero` · `GET /spider/clear` · `GET /spider/update/single` · `GET /spider/class/cover` | Bắt đầu thu thập, xóa dữ liệu và thu thập lại, cập nhật từng phim lẻ, đặt lại danh mục |
| Phim | `POST /film/add` · `GET /film/search/list` · `GET /film/search/del` | Thêm phim, tìm kiếm, xóa |
| Danh mục | `GET /film/class/tree` · `GET /film/class/find` · `POST /film/class/update` · `GET /film/class/del` | Cây danh mục |
| Tệp tin | `POST /file/upload` · `GET /file/del` · `GET /file/list` | Tải lên hình ảnh và thư viện ảnh |

#### 3. Ví dụ dữ liệu phản hồi API:

> Các ví dụ dưới đây lấy từ phiên bản trước khi cải tạo, các trường dữ liệu có thể đã được thêm hoặc bớt, vui lòng căn cứ theo phản hồi thực tế của API.

- `/index` Dữ liệu trang chủ

```text
{
    "code": 0,		// Mã trạng thái
    "data": {		// Nội dung dữ liệu
        "category": {				// Thông tin danh mục
            "id": 0,				// ID danh mục
            "name": "xxx",			// Tên danh mục
            "pid": 0,				// ID danh mục cha
            "show": false,			// Có hiển thị hay không
            "children": [], 			// Thông tin danh mục con
        },
        "content": [				// Dữ liệu khu vực nội dung
            {
                "hot": [			// Phim đang hot
                    {
                        "CreatedAt": "2024-01-13T19:04:01+08:00",		// Thời gian tạo
                        "DeletedAt": null,				// Thời gian xóa
                        "ID": 100,						// ID
                        "UpdatedAt": "2024-01-13T19:04:01+08:00",	// Thời gian cập nhật
                        "area": "xxx",					// Khu vực
                        "cName": "xxx",					// Tên danh mục
                        "cid": 45,					// ID danh mục
                        "classTag": "xxx",				// Thẻ cốt truyện / thể loại
                        "hits": 0,					// Độ phổ biến
                        "initial": "X",					// Chữ cái đầu
                        "language": "xxx",				// Ngôn ngữ 
                        "mid": 10000,					// ID phim
                        "name": "xxx",					// Tên phim
                        "pid": 1,					// ID danh mục cha
                        "releaseStamp": 1704880403,		// Dấu thời gian phát hành
                        "remarks": "xxx",			 	// Ghi chú [Trailer|Hoàn tất|Cập nhật đến tập xx]
                        "score": 0,						// Điểm đánh giá
                        "state": "xx",					// Trạng thái: Phim chính | Trailer
                        "subTitle": "xxx",				// Tiêu đề phụ, tên khác
                        "updateStamp": 1704880403,		// Dấu thời gian cập nhật
                        "year": 2024,					// Năm
                    }
                ],	
        		"movies": [			// Phim mới cập nhật gần đây
                    {
                        "id": 10000,						// ID phim
                        "cid": 6,					// ID danh mục
                        "pid": 1,					// ID danh mục cha
                        "name": "xxxx",						// Tên phim
                        "subTitle": "xxxx",					// Tiêu đề phụ, tên khác
                        "cName": "xxx",						// Tên danh mục
                        "state": "Phim chính",						// Trạng thái phim
                        "picture": "[http://xxxx.jpg](http://xxxx.jpg)",		// URL ảnh poster
                        "actor": "xxx,xxx", 				// Diễn viên
                        "director": "xxx,xxx",				// Đạo diễn
                        "blurb": "",						// Tóm tắt nội dung
                        "remarks": "HD", 					// Ghi chú [Trailer|Hoàn tất|Cập nhật đến tập xx]
                        "area": "xxx",						// Khu vực
                        "year": "2024" 						// Năm
                    }
                ],
        		"nav": [						// Thông tin điều hướng
                    {	
                    	"id": 0,				// ID danh mục
       					"name": "xxxx", 		// Tên danh mục
       					"pid": 0,				// ID danh mục cha
       					"show": false,			// Có hiển thị hay không
       					"children": [], 		// Thông tin danh mục con
                    }
                ]
            },
        ]
    },
    msg: "", 	// Thông báo
}
```

- `/config/basic` Thông tin cấu hình cơ bản website

```text
{
    "code": 0,
    "data": {
        "siteName": "GoFilm",					// Tên website
        "domain": "[http://127.0.0.1:3600](http://127.0.0.1:3600)",			// Tên miền
        "logo": "[https://xxx.jpg](https://xxx.jpg)",				// Logo website
        "keyword": "xxxx, xxxx",				// Từ khóa tìm kiếm của website
        "describe": "xxxxxxx",					// Mô tả website
        "state": true,						// Trạng thái hoạt động của trang
        "hint": "Website đang nâng cấp, tạm thời không thể truy cập !!!" 		// Thông báo khi trang đóng cửa
    },
    "msg": ""
}
```

- `/navCategory` Thông tin danh mục trên header trang chủ

```text
{
    "code": 0,
    "data": [
             {	
                    "id": 0,				// ID danh mục
       				"name": "xxxx", 			// Tên danh mục
       				"pid": 0,					// ID danh mục cha
       				"show": false,				// Có hiển thị hay không
              },
    ],
    "msg": ""
}
```

- `/filmDetail` Thông tin chi tiết phim

```text
 {
    "code": 0,
    "data": {
        "detail": {									// Thông tin chi tiết phim
            "id": 100000,							// ID phim
            "cid": 30,								// ID danh mục phim
            "pid": 4,								// ID danh mục cha
            "name": "xxx",							// Tên phim
            "picture": "[https://xxx.jpg](https://xxx.jpg)",			// URL ảnh bìa poster
            "playFrom": [ "xxx","xxx" ],			// Nguồn phát
            "DownFrom": "http",						// Phương thức tải xuống
            "playList": [ 							// Danh sách địa chỉ phát (trang chính)
                {
                    "episode": "Tập xx",					// Số tập
                    "link": "https://xxx/index.m3u8"		// URL phát video
                },
            ],	
            "downloadList": [ 						// Danh sách địa chỉ tải xuống
            	 {
                    "episode": "Tập xx",					// Số tập
                    "link": "https://xxx/index.m3u8"			// URL phát/tải video
               	 },
            ],	
            "descriptor": { 						// Chi tiết mô tả phim
            	"subTitle": "",						// Tiêu đề phụ, tên khác
                "cName": "xxxx",					// Tên danh mục
                "enName": "xxx",					// Tên pinyin tiếng Trung của phim
                "initial": "X",						// Chữ cái đầu của tên phim
                "classTag": "xxxx",					// Thẻ nội dung
                "actor": "xxx,xxx",					// Diễn viên
                "director": "xxx",					// Đạo diễn
                "writer": "xxx",					// Tác giả / biên kịch
                "blurb": "xxx",						// Tóm tắt ngắn (mặc định)
                "remarks": "Cập nhật đến tập xx",			// Tiến độ cập nhật
                "releaseDate": "2024-01-06",		// Ngày phát hành
                "area": "xxx",						// Khu vực
                "language": "xxx",					// Ngôn ngữ
                "year": "2024",						// Năm
                "state": "Phim chính",					// Trạng thái: Phim chính | Trailer
                "updateTime": "2024-01-13 00:51:21",		// Thời gian cập nhật
                "addTime": 1704511497,				// Dấu thời gian thêm vào
                "dbId": 26373174,					// ID Douban
                "dbScore": "0.0",					// Điểm Douban
                "hits": 0,							// Độ phổ biến
                "content": "xxx"					// Tóm tắt nội dung phim (đầy đủ)
            },	
            "list": [ 								// Danh sách địa chỉ phát (toàn bộ các trang)
            	{
                    "id": "xxxxxxxxxxxx",			// ID nguồn phát
                    "name": "HD(xxx)",				// Tên gọi khác của nguồn phát
                    "linkList": [					// Danh sách địa chỉ phát
                         {
                            "episode": "Tập xx",			// Số tập
                            "link": "https://xxx/index.m3u8"		// URL phát video
                         },
                    ]
                },
            ]	
        },
        "relate": [ 		// Gợi ý phim liên quan
        	{
              	"id": 10000,					// ID phim
                "cid": 6,						// ID danh mục
                "pid": 1,						// ID danh mục cha
                "name": "xxxx",					// Tên phim
                "subTitle": "xxxx",				// Tiêu đề phụ, tên khác
                "cName": "xxx",					// Tên danh mục
                "state": "xxx",					// Trạng thái phim
                "picture": "[http://xxxx.jpg](http://xxxx.jpg)",		// URL ảnh poster
                "actor": "xxx,xxx", 			// Diễn viên
                "director": "xxx,xxx",			// Đạo diễn
                "blurb": "",					// Tóm tắt nội dung
                "remarks": "HD", 				// Ghi chú [Trailer|Hoàn tất|Cập nhật đến tập xx]
                "area": "xxx",					// Khu vực
                "year": "2024" 					// Năm
            },
        ]
    },
    "msg": "xxx"
}
```

- `/filmPlayInfo` Thông tin trang phát phim

```text
{
    "code": 0,
    "data": {
        "current": { 	// Thông tin phát hiện tại
            "episode": "Tập xx",					   // Tập đang phát hiện tại
            "link": "https://xxx/index.m3u8"		// URL phát hiện tại
        },
        "currentEpisode": 0,			// Chỉ số tập đang phát hiện tại
        "currentPlayFrom": "xxx",		// ID nguồn phát hiện tại
        "detail": { 		// Chi tiết phim
            "id": 100000,							// ID phim
            "cid": 30,								// ID danh mục phim
            "pid": 4,								// ID danh mục cha
            "name": "xxx",							// Tên phim
            "picture": "[https://xxx.jpg](https://xxx.jpg)",			// URL ảnh bìa poster
            "playFrom": [ "xxx","xxx" ],			// Nguồn phát
            "DownFrom": "http",						// Phương thức tải xuống
            "playList": [ 	// Danh sách địa chỉ phát (trang chính)
                {
                    "episode": "Tập xx",							   // Số tập
                    "link": "https://xxx/index.m3u8"// URL phát video
                },
            ],	
            "downloadList": [ 	// Danh sách địa chỉ tải xuống
                 {
                    "episode": "Tập xx",				// Số tập
                    "link": "https://xxx/index.m3u8"	// URL phát/tải video
                 },
            ],	
            "descriptor": { 	// Chi tiết mô tả phim
                "subTitle": "",						// Tiêu đề phụ, tên khác
                "cName": "xxxx",					// Tên danh mục
                "enName": "xxx",					// Tên pinyin tiếng Trung của phim
                "initial": "X",						// Chữ cái đầu của tên phim
                "classTag": "xxxx",					// Thẻ nội dung
                "actor": "xxx,xxx",					// Diễn viên
                "director": "xxx",					// Đạo diễn
                "writer": "xxx",					// Tác giả / biên kịch
                "blurb": "xxx",						// Tóm tắt ngắn (mặc định)
                "remarks": "Cập nhật đến tập xx",			// Tiến độ cập nhật
                "releaseDate": "2024-01-06",		// Ngày phát hành
                "area": "xxx",						// Khu vực
                "language": "xxx",					// Ngôn ngữ
                "year": "2024",						// Năm
                "state": "xxx",						// Trạng thái: Phim chính | Trailer
                "updateTime": "2024-01-13 00:51:21",	// Thời gian cập nhật
                "addTime": 1704511497,				// Dấu thời gian thêm vào
                "dbId": 26373174,					// ID Douban
                "dbScore": "0.0",					// Điểm Douban
                "hits": 0,							// Độ phổ biến
                "content": "xxx"					// Tóm tắt nội dung phim (đầy đủ)
            },	
            "list": [ 		// Danh sách địa chỉ phát (toàn bộ các trang)
                {
                    "id": "xxxxxxxxxxxx",			// ID nguồn phát
                    "name": "HD(xxx)",				// Tên gọi khác của nguồn phát
                    "linkList": [					// Danh sách địa chỉ phát
                         {
                            "episode": "Tập xx",					   // Số tập
                            "link": "https://xxx/index.m3u8"		// URL phát video
                         },
                    ]
                },
            ]	
        },							
        "relate": [ 		// Gợi ý phim liên quan
            {
                "id": 10000,						// ID phim
                "cid": 6,							// ID danh mục
                "pid": 1,							// ID danh mục cha
                "name": "xxxx",						// Tên phim
                "subTitle": "xxxx",					// Tiêu đề phụ, tên khác
                "cName": "xxx",						// Tên danh mục
                "state": "xxx",						// Trạng thái phim
                "picture": "[http://xxxx.jpg](http://xxxx.jpg)",		// URL ảnh poster
                "actor": "xxx,xxx", 				// Diễn viên
                "director": "xxx,xxx",				// Đạo diễn
                "blurb": "",						// Tóm tắt nội dung
                "remarks": "HD", 					// Ghi chú [Trailer|Hoàn tất|Cập nhật đến tập xx]
                "area": "xxx",						// Khu vực
                "year": "2024" 						// Năm
            },
        ]
    },
    "msg": "Lấy thông tin phát phim thành công"
}
```

- `/filmClassify` Dữ liệu trang chủ danh mục phim

```text
{
    "code": 0,
    "data": {
        "content": {		// Dữ liệu khu vực nội dung
            "news": [		// Mới phát hành
            	 "id": 10000,						// ID phim
                "cid": 6,							// ID danh mục
                "pid": 1,							// ID danh mục cha
                "name": "xxxx",						// Tên phim
                "subTitle": "xxxx",					// Tiêu đề phụ, tên khác
                "cName": "xxx",						// Tên danh mục
                "state": "xxx",						// Trạng thái phim
                "picture": "[http://xxxx.jpg](http://xxxx.jpg)",		// URL ảnh poster
                "actor": "xxx,xxx", 				// Diễn viên
                "director": "xxx,xxx",				// Đạo diễn
                "blurb": "",						// Tóm tắt nội dung
                "remarks": "HD", 					// Ghi chú [Trailer|Hoàn tất|Cập nhật đến tập xx]
                "area": "xxx",						// Khu vực
                "year": "2024" 						// Năm
            ],
            "recent": [ 	// Cập nhật gần đây
            	 "id": 10000,						// ID phim
                "cid": 6,							// ID danh mục
                "pid": 1,							// ID danh mục cha
                "name": "xxxx",						// Tên phim
                "subTitle": "xxxx",					// Tiêu đề phụ, tên khác
                "cName": "xxx",						// Tên danh mục
                "state": "xxx",						// Trạng thái phim
                "picture": "[http://xxxx.jpg](http://xxxx.jpg)",		// URL ảnh poster
                "actor": "xxx,xxx", 				// Diễn viên
                "director": "xxx,xxx",				// Đạo diễn
                "blurb": "",						// Tóm tắt nội dung
                "remarks": "HD", 					// Ghi chú [Trailer|Hoàn tất|Cập nhật đến tập xx]
                "area": "xxx",						// Khu vực
                "year": "2024" 						// Năm
            ],
            "top": [ 		// Bảng xếp hạng độ phổ biến
            	 "id": 10000,						// ID phim
                "cid": 6,							// ID danh mục
                "pid": 1,							// ID danh mục cha
                "name": "xxxx",						// Tên phim
                "subTitle": "xxxx",					// Tiêu đề phụ, tên khác
                "cName": "xxx",						// Tên danh mục
                "state": "xxx",						// Trạng thái phim
                "picture": "[http://xxxx.jpg](http://xxxx.jpg)",		// URL ảnh poster
                "actor": "xxx,xxx", 				// Diễn viên
                "director": "xxx,xxx",				// Đạo diễn
                "blurb": "",						// Tóm tắt nội dung
                "remarks": "HD", 					// Ghi chú [Trailer|Hoàn tất|Cập nhật đến tập xx]
                "area": "xxx",						// Khu vực
                "year": "2024" 						// Năm
            ]
        },
        "title": { 			// Dữ liệu khu vực tiêu đề trên cùng (tạm thời chưa dùng)
        	 "id": 0,						// ID danh mục
            "name": "xxx", 					// Tên danh mục
            "pid": 0,						// ID danh mục cha
            "show": false,					// Có hiển thị hay không
            "children": [], 				// Thông tin danh mục con
        }
    },
    "msg": ""
}
```

- `/filmClassidySearch` Dữ liệu trang tìm kiếm theo danh mục phim

```text
{
    "code": 0,
    "data": {
        "list": [ 		// Tập hợp thông tin phim
        	{
                "id": 10000,						// ID phim
                "cid": 6,							// ID danh mục
                "pid": 1,							// ID danh mục cha
                "name": "xxxx",						// Tên phim
                "subTitle": "xxxx",					// Tiêu đề phụ, tên khác
                "cName": "xxx",						// Tên danh mục
                "state": "xxx",						// Trạng thái phim
                "picture": "[http://xxxx.jpg](http://xxxx.jpg)",		// URL ảnh poster
                "actor": "xxx,xxx", 				// Diễn viên
                "director": "xxx,xxx",				// Đạo diễn
                "blurb": "",						// Tóm tắt nội dung
                "remarks": "HD", 					// Ghi chú [Trailer|Hoàn tất|Cập nhật đến tập xx]
                "area": "xxx",						// Khu vực
                "year": "2024" 						// Năm
            }
        ],
        "page": { 		// Thông tin phân trang
        	"pageSize": 49,							// Số mục trên mỗi trang						
            "current": 1,							// Trang hiện tại
            "pageCount": xx,						// Tổng số trang
            "total": xx,							// Tổng số dữ liệu
        },
        "params": { 	// Tham số yêu cầu
        	"Area": "",								// Khu vực
            "Category": "",							// ID danh mục
            "Language": "",							// Ngôn ngữ
            "Pid": "1",								// ID danh mục cha
            "Plot": "",								// Cốt truyện / thể loại
            "Sort": "xxx",							// Cách sắp xếp
            "Year": "",								// Năm
        },
        "search": { 	// Thông tin nhóm thẻ danh mục
        	"sortList": [ "Category","Plot","Area","Language","Year","Sort" ], 		// Thứ tự sắp xếp dữ liệu thẻ, giá trị cố định
            "tags": { 			// Nhóm thẻ, dùng để hiển thị Tag lọc trên trang
            	"Area": [ { Name:"", Value:"" } ],								
                "Category": [ { Name:"", Value:"" } ],
                "Initial": [ { Name:"", Value:"" } ],
                "Language": [ { Name:"", Value:"" } ],
                "Plot": [ { Name:"", Value:"" } ],
                "Sort": [ { Name:"", Value:"" } ],
                "Year": [ { Name:"", Value:"" } ]
            },
            "titles": { 		// Ánh xạ tiêu đề nhóm thẻ (giá trị cố định)
            	"Area": "Khu vực",
                "Category": "Thể loại",
                "Initial": "Chữ cái đầu",
                "Language": "Ngôn ngữ",
                "Plot": "Cốt truyện",
                "Sort": "Sắp xếp",
                "Year": "Năm"
            }
        },				
        "title": { 		// Thông tin danh mục cấp 1 hiện tại
        	"id": 1,				// ID danh mục
            "pid": 0,				// ID danh mục cha
            "name": "xxx",			// Tên danh mục
            "show": true,			// Có hiển thị hay không
        }
    },
    "msg": ""
}
```