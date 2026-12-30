package SystemInit

import (
	"log"
	"server/config"
	"server/model/system"
	"server/plugin/common/util"
	"server/plugin/spider"
)

func SpiderInit() error {
	if err := FilmSourceInit(); err != nil {
		return err
	}
	CollectCrontabInit()
	return nil
}

func FilmSourceInit() error {
	return system.MigrateJuliangSource()
}

func CollectCrontabInit() {
	if system.ExistTask() {
		for _, task := range system.GetAllFilmTask() {
			cid, err := spider.AddCron(task.Id, task.Spec)
			if err != nil {
				log.Println("Khôi phục tác vụ tự động thất bại: ", err.Error())
				continue
			}
			task.Cid = cid
			system.UpdateFilmTask(task)
		}
	} else {
		collectTask := system.FilmCollectTask{Id: util.GenerateSalt(), Time: config.DefaultUpdateTime, Spec: config.DefaultUpdateSpec,
			Model: 0, State: false, Remark: "Cứ 20 phút tự động cập nhật dữ liệu của các nguồn đang bật một lần"}
		cid, err := spider.AddCron(collectTask.Id, collectTask.Spec)
		if err != nil {
			log.Println("Thêm tác vụ định kỳ cập nhật phim thất bại: ", err.Error())
			return
		}
		collectTask.Cid = cid
		system.SaveFilmTask(collectTask)

		recoverTask := system.FilmCollectTask{Id: util.GenerateSalt(), Time: 0, Spec: config.EveryWeekSpec,
			Model: 2, State: false, Remark: "3 giờ sáng Chủ nhật hằng tuần dọn bản ghi thu thập thất bại một lần"}
		cid, err = spider.AddCron(recoverTask.Id, recoverTask.Spec)
		if err != nil {
			log.Println("Thêm tác vụ định kỳ khôi phục thu thập thất bại thất bại: ", err.Error())
			return
		}
		recoverTask.Cid = cid
		system.SaveFilmTask(recoverTask)

	}

	spider.CronCollect.Start()
}
