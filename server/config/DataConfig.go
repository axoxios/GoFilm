package config

import (
	"os"
	"strings"
	"time"
)

/*
  Định nghĩa các key lưu trong cơ sở dữ liệu và tham số cấu hình khi chương trình chạy
  Thông tin kết nối cơ sở dữ liệu đều lấy từ biến môi trường; cục bộ mặc định dùng sqlite, khi triển khai chuyển sang postgres
*/

// Env lấy biến môi trường, trả về giá trị mặc định nếu không tồn tại
func Env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// -------------------------System Config-----------------------------------
var (
	// ListenerPort cổng lắng nghe của dịch vụ web
	ListenerPort = Env("PORT", "3601")

	// DBDriver loại cơ sở dữ liệu, hỗ trợ sqlite | postgres
	DBDriver = strings.ToLower(Env("DB_DRIVER", "sqlite"))

	// DBDsn thông tin kết nối cơ sở dữ liệu; sqlite là đường dẫn tệp, postgres là chuỗi kết nối
	DBDsn = Env("DB_DSN", Env("DATABASE_URL", "./data/gofilm.db"))

	// DBLog có in các câu SQL cơ sở dữ liệu thực thi hay không
	DBLog = Env("DB_LOG", "0") == "1"

	// StaticDir thư mục bản build frontend; nếu tồn tại, backend trực tiếp phục vụ
	StaticDir = Env("STATIC_DIR", "./static/web")

	// FilmPictureUploadDir thư mục lưu hình ảnh tải lên/đồng bộ
	FilmPictureUploadDir = Env("UPLOAD_DIR", "./static/upload/gallery")
)

const (
	// MAXGoroutine giới hạn số goroutine khi chạy spider
	MAXGoroutine = 10

	// FilmScanSize lượng dữ liệu xử lý mỗi lần khi đồng bộ dữ liệu phim
	FilmScanSize = 50

	FilmPictureUrlPath = "/upload/pic/poster/"
	FilmPictureAccess  = "/api/upload/pic/poster/"
)

// -------------------------key cấu hình hệ thống-----------------------------------
const (
	// CategoryTreeKey key cây danh mục
	CategoryTreeKey = "category.tree"

	// FilmExpired thời hạn của dữ liệu dài hạn (cây danh mục), tạm đặt 10 năm
	FilmExpired = time.Hour * 24 * 365 * 10

	// IndexCacheExpired thời hạn bộ nhớ đệm dữ liệu trang chủ
	IndexCacheExpired = time.Minute * 30
)

const (
	AuthUserClaims = "UserClaims"
)

// -------------------------các key liên quan đến quản trị (manage)----------------------------------
const (
	// FilmSourceListKey key danh sách thông tin API thu thập
	FilmSourceListKey = "collect.source.list"
	// ManageConfigExpired key cấu hình quản trị có hiệu lực dài hạn, tạm đặt 10 năm
	ManageConfigExpired = time.Hour * 24 * 365 * 10
	// SiteConfigBasic cấu hình tham số trang web
	SiteConfigBasic = "site.config.basic"
	// BannersKey key thành phần banner luân phiên
	BannersKey = "site.banners"

	// FilmCrontabKey thông tin danh sách tác vụ định kỳ
	FilmCrontabKey = "collect.cron.tasks"
	// DefaultUpdateSpec chạy mỗi 20 phút một lần
	DefaultUpdateSpec = "0 */20 * * * ?"
	// EveryWeekSpec chạy lúc 3 giờ sáng mỗi tuần một lần
	EveryWeekSpec = "0 0 3 * * 0"
	// DefaultUpdateTime mỗi lần thu thập các phim cập nhật trong 3 giờ gần nhất
	DefaultUpdateTime = 3
	// DefaultRankSize số mục trong bảng xếp hạng trang chủ
	DefaultRankSize = 10
)

// -------------------------các key bộ nhớ đệm liên quan đến Web API-----------------------------------
const (
	// IndexCacheKey bộ nhớ đệm dữ liệu trang chủ. Có phiên bản để tránh bộ nhớ đệm ID phim dạng số của bản cũ.
	IndexCacheKey = "cache.index.movie-id-string.v1"
	// FilmClassKey bộ nhớ đệm danh sách danh mục gốc của nguồn thu thập
	FilmClassKey = "collect.class"
)

// -------------------------Database Connection Params-----------------------------------
const (
	// SearchTableName tên bảng dữ liệu lưu thông tin tìm kiếm
	SearchTableName        = "search"
	UserTableName          = "users"
	MovieDetailName        = "movie_details"
	SlaveMovieInfo         = "slave_infos"
	UserIdInitialVal       = 10000
	FileTableName          = "files"
	FailureRecordTableName = "failure_records"
	TopicTableName         = "topics"
	SysConfigTableName     = "sys_config"
	SearchTagTableName     = "search_tags"
	UserTokenTableName     = "user_tokens"
	PictureQueueTableName  = "picture_queue"
)
