package main

import (
	"fmt"
	"log"
	"server/config"
	"server/model/system"
	"server/plugin/SystemInit"
	"server/plugin/cache"
	"server/plugin/db"
	"server/router"
)

func init() {
	// Khởi tạo kết nối cơ sở dữ liệu; sqlite hay postgres do DB_DRIVER quyết định
	if err := db.Init(); err != nil {
		panic(err)
	}
}

func main() {
	start()
}

func start() {
	// Trước khi khởi động, thực hiện khởi tạo nội dung cơ sở dữ liệu
	DefaultDataInit()
	cache.InitFromEnv()
	defer cache.Default.Close()
	// Bắt đầu lắng nghe định tuyến
	r := router.SetupRouter()
	log.Printf("GoFilm(%s) listening on :%s", db.Driver, config.ListenerPort)
	_ = r.Run(fmt.Sprintf(":%s", config.ListenerPort))
}

func DefaultDataInit() {
	// Khởi tạo cấu trúc bảng và dữ liệu cơ bản, có thể chạy lặp lại
	SystemInit.TableInIt()
	// Bổ sung cấu hình cơ bản của trang web nếu còn thiếu
	if len(system.GetSiteBasic().SiteName) <= 0 {
		SystemInit.BasicConfigInit()
	}
	// Bổ sung dữ liệu banner nếu còn thiếu
	if len(system.GetBanners()) <= 0 {
		SystemInit.BannersInit()
	}
	// Khởi tạo danh sách nguồn phim và khôi phục tác vụ định kỳ
	if err := SystemInit.SpiderInit(); err != nil {
		panic(fmt.Errorf("Di chuyển cấu hình nguồn thu thập thất bại, chưa khởi động tác vụ định kỳ: %w", err))
	}
}
