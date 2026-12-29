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

// ------------------------------------------------------ Quản lý tác vụ định kỳ ------------------------------------------------------

// FilmCronTaskList 获取所有的定时任务信息
func FilmCronTaskList(c *gin.Context) {
	tl := logic.CL.GetFilmCrontab()
	if len(tl) <= 0 {
		system.Failed("Chưa có thông tin tác vụ định kỳ", c)
		return
	}
	system.Success(tl, "Lấy danh sách tác vụ định kỳ thành công", c)
}

// GetFilmCronTask 通过Id获取对应的定时任务信息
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

// FilmCronAdd 添加定时任务
func FilmCronAdd(c *gin.Context) {
	var vo = system.FilmCronVo{}
	// 获取请求参数
	if err := c.ShouldBindJSON(&vo); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	// 校验请求参数
	if err := validTaskAddVo(vo); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	// 去除cron表达式左右空格
	vo.Spec = strings.TrimSpace(vo.Spec)
	// 执行 定时任务信息保存逻辑
	if err := logic.CL.AddFilmCrontab(vo); err != nil {
		system.Failed(fmt.Sprint("Thêm tác vụ định kỳ thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Thêm tác vụ định kỳ thành công", c)
}

// FilmCronUpdate 更新定时任务信息
func FilmCronUpdate(c *gin.Context) {
	var t = system.FilmCollectTask{}
	// 获取请求参数
	if err := c.ShouldBindJSON(&t); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	// 校验必要参数
	if err := validTaskInfo(t); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	// 获取未更新的task信息
	task, err := logic.CL.GetFilmCrontabById(t.Id)
	if err != nil {
		system.Failed(fmt.Sprint("Cập nhật thất bại: ", err.Error()), c)
		return
	}
	// 将task的可变更属性进行更新
	task.Ids = t.Ids
	task.Time = t.Time
	task.State = t.State
	task.Remark = t.Remark
	// 将变更后的task更新到系统中
	logic.CL.UpdateFilmCron(task)
	system.SuccessOnlyMsg(fmt.Sprintf("Cập nhật tác vụ định kỳ [%s] thành công", task.Id), c)
}

// ChangeTaskState 开启 | 关闭Id 对应的定时任务
func ChangeTaskState(c *gin.Context) {
	var t = system.FilmCollectTask{}
	// 获取请求参数
	if err := c.ShouldBindJSON(&t); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	// 获取未更新的task信息
	task, err := logic.CL.GetFilmCrontabById(t.Id)
	if err != nil {
		system.Failed(fmt.Sprint("Cập nhật thất bại: ", err.Error()), c)
		return
	}
	// 修改task的状态
	task.State = t.State
	// 将变更后的task更新到系统中
	logic.CL.UpdateFilmCron(task)
	system.SuccessOnlyMsg(fmt.Sprintf("Cập nhật tác vụ định kỳ [%s] thành công", task.Id), c)
}

// DelFilmCron 删除定时任务
func DelFilmCron(c *gin.Context) {
	id := c.DefaultQuery("id", "")
	if id == "" {
		system.Failed("Xóa tác vụ định kỳ thất bại, ID tác vụ không được để trống", c)
		return
	}
	// 如果Id不为空则执行删除逻辑
	if err := logic.CL.DelFilmCrontab(id); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg(fmt.Sprintf("Đã xóa tác vụ định kỳ [%s]", id), c)
}

// -------------------------------------------------- Kiểm tra tham số --------------------------------------------------

// 定时任务必要属性校验
func validTaskInfo(t system.FilmCollectTask) error {
	if len(t.Id) <= 0 {
		return errors.New("Kiểm tra tham số thất bại, ID tác vụ không được để trống")
	}
	if t.Time == 0 {
		return errors.New("Kiểm tra tham số thất bại, khoảng thời gian thu thập không được bằng 0")
	}
	return nil
}

// kiểm tra tham số khi thêm tác vụ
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
