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
	if err := db.Init(); err != nil {
		panic(err)
	}
}

func main() {
	start()
}

func start() {
	DefaultDataInit()
	cache.InitFromEnv()
	defer cache.Default.Close()
	r := router.SetupRouter()
	log.Printf("GoFilm(%s) listening on :%s", db.Driver, config.ListenerPort)
	_ = r.Run(fmt.Sprintf(":%s", config.ListenerPort))
}

func DefaultDataInit() {
	SystemInit.TableInIt()
	if len(system.GetSiteBasic().SiteName) <= 0 {
		SystemInit.BasicConfigInit()
	}
	if len(system.GetBanners()) <= 0 {
		SystemInit.BannersInit()
	}
	if err := SystemInit.SpiderInit(); err != nil {
		panic(fmt.Errorf("Di chuyển cấu hình nguồn thu thập thất bại, chưa khởi động tác vụ định kỳ: %w", err))
	}
}
