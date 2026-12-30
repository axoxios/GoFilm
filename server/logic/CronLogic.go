package logic

import (
	"errors"
	"fmt"
	"server/model/system"
	"server/plugin/common/util"
	"server/plugin/spider"
	"time"
)

type CronLogic struct {
}

var CL *CronLogic

func (cl *CronLogic) AddFilmCrontab(cv system.FilmCronVo) error {
	if err := spider.ValidSpec(cv.Spec); err != nil {
		return err
	}
	task := system.FilmCollectTask{Id: util.GenerateSalt(), Ids: cv.Ids, Time: cv.Time, Spec: cv.Spec, Model: cv.Model, State: cv.State, Remark: cv.Remark}
	cid, err := spider.AddCron(task.Id, task.Spec)
	if err != nil {
		return errors.New(fmt.Sprint("Thêm tác vụ định kỳ thất bại: ", err.Error()))
	}
	task.Cid = cid
	system.SaveFilmTask(task)
	return nil
}

func (cl *CronLogic) GetFilmCrontab() []system.CronTaskVo {
	cst := time.FixedZone("UTC", 8*3600)
	var l []system.CronTaskVo
	tl := system.GetAllFilmTask()
	for _, t := range tl {
		e := spider.GetEntryById(t.Cid)
		taskVo := system.CronTaskVo{FilmCollectTask: t, PreV: e.Prev.In(cst).Format(time.DateTime), Next: e.Next.In(cst).Format(time.DateTime)}
		l = append(l, taskVo)
	}
	return l
}

func (cl *CronLogic) GetFilmCrontabById(id string) (system.FilmCollectTask, error) {
	t, err := system.GetFilmTaskById(id)
	//e := spider.GetEntryById(t.Cid)
	//taskVo := system.CronTaskVo{FilmCollectTask: t, PreV: e.Prev.Format(time.DateTime), Next: e.Next.Format(time.DateTime)}
	return t, err
}

func (cl *CronLogic) ChangeFilmCrontab(id string, state bool) error {
	ft, err := system.GetFilmTaskById(id)
	if err != nil {
		return errors.New(fmt.Sprintf("Dừng tác vụ định kỳ thất bại: %s", err.Error()))
	}
	ft.State = state
	system.UpdateFilmTask(ft)
	return err
}

func (cl *CronLogic) UpdateFilmCron(t system.FilmCollectTask) {
	system.UpdateFilmTask(t)
}

func (cl *CronLogic) DelFilmCrontab(id string) error {
	ft, err := system.GetFilmTaskById(id)
	if err != nil {
		return errors.New(fmt.Sprintf("Xóa tác vụ định kỳ thất bại: %s", err.Error()))
	}
	spider.RemoveCron(ft.Cid)
	system.DelFilmTask(id)
	return nil
}
