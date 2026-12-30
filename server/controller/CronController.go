package controller

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"server/logic"
	"server/model/system"
	"server/plugin/spider"
	"strings"
)


func FilmCronTaskList(c *gin.Context) {
	tl := logic.CL.GetFilmCrontab()
	if len(tl) <= 0 {
		system.Failed("Chưa có thông tin tác vụ định kỳ", c)
		return
	}
	system.Success(tl, "Lấy danh sách tác vụ định kỳ thành công", c)
}

func GetFilmCronTask(c *gin.Context) {
	id := c.DefaultQuery("id", "")
	if id == "" {
		system.Failed("Lấy thông tin tác vụ định kỳ thất bại, ID tác vụ không được để trống", c)
		return
	}
	task, err := logic.CL.GetFilmCrontabById(id)
	if err != nil {
		system.Failed(fmt.Sprint("Lấy thông tin tác vụ định kỳ thất bại", err.Error()), c)
		return
	}
	system.Success(task, "Lấy chi tiết tác vụ định kỳ thành công", c)
}

func FilmCronAdd(c *gin.Context) {
	var vo = system.FilmCronVo{}
	if err := c.ShouldBindJSON(&vo); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if err := validTaskAddVo(vo); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	vo.Spec = strings.TrimSpace(vo.Spec)
	if err := logic.CL.AddFilmCrontab(vo); err != nil {
		system.Failed(fmt.Sprint("Thêm tác vụ định kỳ thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Thêm tác vụ định kỳ thành công", c)
}

func FilmCronUpdate(c *gin.Context) {
	var t = system.FilmCollectTask{}
	if err := c.ShouldBindJSON(&t); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if err := validTaskInfo(t); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	task, err := logic.CL.GetFilmCrontabById(t.Id)
	if err != nil {
		system.Failed(fmt.Sprint("Cập nhật thất bại: ", err.Error()), c)
		return
	}
	task.Ids = t.Ids
	task.Time = t.Time
	task.State = t.State
	task.Remark = t.Remark
	logic.CL.UpdateFilmCron(task)
	system.SuccessOnlyMsg(fmt.Sprintf("Cập nhật tác vụ định kỳ [%s] thành công", task.Id), c)
}

func ChangeTaskState(c *gin.Context) {
	var t = system.FilmCollectTask{}
	if err := c.ShouldBindJSON(&t); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	task, err := logic.CL.GetFilmCrontabById(t.Id)
	if err != nil {
		system.Failed(fmt.Sprint("Cập nhật thất bại: ", err.Error()), c)
		return
	}
	task.State = t.State
	logic.CL.UpdateFilmCron(task)
	system.SuccessOnlyMsg(fmt.Sprintf("Cập nhật tác vụ định kỳ [%s] thành công", task.Id), c)
}

func DelFilmCron(c *gin.Context) {
	id := c.DefaultQuery("id", "")
	if id == "" {
		system.Failed("Xóa tác vụ định kỳ thất bại, ID tác vụ không được để trống", c)
		return
	}
	if err := logic.CL.DelFilmCrontab(id); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg(fmt.Sprintf("Đã xóa tác vụ định kỳ [%s]", id), c)
}


func validTaskInfo(t system.FilmCollectTask) error {
	if len(t.Id) <= 0 {
		return errors.New("Kiểm tra tham số thất bại, ID tác vụ không được để trống")
	}
	if t.Time == 0 {
		return errors.New("Kiểm tra tham số thất bại, khoảng thời gian thu thập không được bằng 0")
	}
	return nil
}

func validTaskAddVo(vo system.FilmCronVo) error {
	switch vo.Model {
	case 0:
		if vo.Time == 0 {
			return errors.New("Kiểm tra tham số thất bại, khoảng thời gian thu thập không được bằng 0")
		}
	case 1:
		if vo.Time == 0 {
			return errors.New("Kiểm tra tham số thất bại, khoảng thời gian thu thập không được bằng 0")
		}
		if vo.Ids == nil || len(vo.Ids) <= 0 {
			return errors.New("Kiểm tra tham số thất bại, bản cập nhật tùy chỉnh chưa gắn với nguồn thu thập nào")
		}
	case 2:
		break
	default:
		return errors.New("Kiểm tra tham số thất bại, loại tác vụ chưa được định nghĩa")
	}
	//if vo.Model != 0 && vo.Model != 1 && vo.Model != 2 {
	//	return errors.New("Kiểm tra tham số thất bại, loại tác vụ chưa được định nghĩa")
	//}
	//if vo.Time == 0 {
	//	return errors.New("Kiểm tra tham số thất bại, khoảng thời gian thu thập không được bằng 0")
	//}
	if err := spider.ValidSpec(vo.Spec); err != nil {
		return errors.New(fmt.Sprint("Kiểm tra tham số thất bại, biểu thức cron không hợp lệ: ", err.Error()))
	}
	//if vo.Model == 1 && (vo.Ids == nil || len(vo.Ids) <= 0) {
	//	return errors.New("Kiểm tra tham số thất bại, bản cập nhật tùy chỉnh chưa gắn với nguồn thu thập nào")
	//}
	return nil
}
