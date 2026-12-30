package config

import (
	"os"
	"strings"
	"time"
)


func Env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

var (
	ListenerPort = Env("PORT", "3601")

	DBDriver = strings.ToLower(Env("DB_DRIVER", "sqlite"))

	DBDsn = Env("DB_DSN", Env("DATABASE_URL", "./data/gofilm.db"))

	DBLog = Env("DB_LOG", "0") == "1"

	StaticDir = Env("STATIC_DIR", "./static/web")

	FilmPictureUploadDir = Env("UPLOAD_DIR", "./static/upload/gallery")
)

const (
	MAXGoroutine = 10

	FilmScanSize = 50

	FilmPictureUrlPath = "/upload/pic/poster/"
	FilmPictureAccess  = "/api/upload/pic/poster/"
)

const (
	CategoryTreeKey = "category.tree"

	FilmExpired = time.Hour * 24 * 365 * 10

	IndexCacheExpired = time.Minute * 30
)

const (
	AuthUserClaims = "UserClaims"
)

const (
	FilmSourceListKey = "collect.source.list"
	ManageConfigExpired = time.Hour * 24 * 365 * 10
	SiteConfigBasic = "site.config.basic"
	BannersKey = "site.banners"

	FilmCrontabKey = "collect.cron.tasks"
	DefaultUpdateSpec = "0 */20 * * * ?"
	EveryWeekSpec = "0 0 3 * * 0"
	DefaultUpdateTime = 3
	DefaultRankSize = 10
)

const (
	IndexCacheKey = "cache.index.movie-id-string.v1"
	FilmClassKey = "collect.class"
)

const (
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
