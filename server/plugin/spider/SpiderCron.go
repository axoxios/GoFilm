package spider

import (
	"errors"
	"fmt"
	"log"
	"server/model/system"

	"github.com/robfig/cron/v3"
)

var (
	CronCollect *cron.Cron = CreateCron()
)

func CreateCron() *cron.Cron {
	return cron.New(cron.WithSeconds())
}

func AddCron(id, spec string) (cron.EntryID, error) {
	if err := ValidSpec(spec); err != nil {
		return -99, errors.New(fmt.Sprint("Thêm tác vụ định kỳ thất bại, biểu thức Cron không hợp lệ: ", err.Error()))
	}
	return CronCollect.AddFunc(spec, func() {
		ft, err := system.GetFilmTaskById(id)
		if err != nil {
			log.Println("FilmCollectCron Exec Failed: ", err)
		}
		if ft.State {
			switch ft.Model {
			case 0:
				AutoCollect(ft.Time)
				log.Println("Thực thi một lần tác vụ tự động cập nhật phim của các nguồn đang bật")
			case 1:
				BatchCollect(ft.Time, ft.Ids...)
				log.Println("Thực thi một lần tác vụ tự động cập nhật phim của nguồn được chỉ định")
			case 2:
				FullRecoverSpider()
				log.Println("Thực thi một lần tác vụ xử lý bản ghi thu thập thất bại")
			case 3:
				log.Println("Thực thi một lần tác vụ đồng bộ thông tin phim của mọi nguồn (đã ngừng dùng)")
			}
		}
	})

}

func RemoveCron(id cron.EntryID) {
	CronCollect.Remove(id)
}

func GetEntryById(id cron.EntryID) cron.Entry {
	//log.Printf("CronInfo: %+v\n", CronCollect.Entries())
	//log.Println("Corn Next Execute Time:", CronCollect.Entry(id).Next.Format(time.DateTime))
	return CronCollect.Entry(id)
}

func ValidSpec(spec string) error {
	parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	//if _, err := parser.Parse(spec); err != nil {
	//	return err
	//}
	_, err := parser.Parse(spec)
	return err
}

func ClearCache() {
	system.ClearPublicCache()
}
