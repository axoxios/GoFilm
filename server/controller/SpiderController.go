package controller

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/config"
	"server/logic"
	"server/model/system"
	"server/plugin/spider"
	"strconv"
)

// CollectFilm 开启ID对应的资源站的采集任务
func CollectFilm(c *gin.Context) {
	id := c.DefaultQuery("id", "")
	hourStr := c.DefaultQuery("h", "0")
	if id == "" || hourStr == "0" {
		system.Failed("Khởi động tác vụ thu thập thất bại, thiếu tham số cần thiết", c)
		return
	}
	h, err := strconv.Atoi(hourStr)
	if err != nil {
		system.Failed("Khởi động tác vụ thu thập thất bại, khoảng thời gian thu thập không đúng quy định", c)
		return
	}
	// 执行采集逻处理逻辑
	if err = logic.SL.StartCollect(id, h); err != nil {
		system.Failed(fmt.Sprint("Khởi động tác vụ thu thập thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Đã khởi động tác vụ thu thập", c)
}

// StarSpider 开启并执行采集任务
func StarSpider(c *gin.Context) {
	var cp system.CollectParams
	// 获取请求参数
	if err := c.ShouldBindJSON(&cp); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if cp.Time == 0 {
		system.Failed("Khởi động thu thập thất bại, khoảng thời gian thu thập không được bằng 0", c)
		return
	}
	// 根据 Batch 执行对应的逻辑
	if cp.Batch {
		// 执行批量采集
		if cp.Ids == nil || len(cp.Ids) <= 0 {
			system.Failed("Khởi động thu thập hàng loạt thất bại, thông tin nguồn thu thập liên quan đang trống", c)
			return
		}
		// 执行批量采集
		if err := logic.SL.BatchCollect(cp.Time, cp.Ids); err != nil {
			system.Failed(fmt.Sprint("Khởi động thu thập hàng loạt thất bại: ", err.Error()), c)
			return
		}
	} else {
		if len(cp.Id) <= 0 {
			system.Failed("Khởi động thu thập hàng loạt thất bại, không lấy được ID nguồn thu thập", c)
			return
		}
		if err := logic.SL.StartCollect(cp.Id, cp.Time); err != nil {
			system.Failed(fmt.Sprint("Khởi động tác vụ thu thập thất bại: ", err.Error()), c)
			return
		}
	}
	// 返回成功执行的信息
	system.SuccessOnlyMsg("Đã khởi động tác vụ thu thập", c)
}

// ClearAllFilm 删除所有film信息
func ClearAllFilm(c *gin.Context) {
	// 清空采集数据进行重新采集前校验输入的密码是否正确
	pwd := c.DefaultQuery("password", "")
	// 如密码错误则不执行后续操作
	if !verifyPassword(c, pwd) {
		system.Failed("Đặt lại thất bại, xác minh khóa bí mật không thành công", c)
		return
	}
	// 删除已采集的所有影片信息
	logic.SL.ClearFilms()
	system.SuccessOnlyMsg("Đã xóa dữ liệu phim", c)
}

// SpiderReset 重置影视数据, 清空库存, 从零开始
func SpiderReset(c *gin.Context) {
	// 清空采集数据进行重新采集前校验输入的密码是否正确
	pwd := c.DefaultQuery("password", "")
	// 如密码错误则不执行后续操作
	if !verifyPassword(c, pwd) {
		system.Failed("Đặt lại thất bại, xác minh mật khẩu không thành công", c)
		return
	}
	// 前置校验通过则清空采集数据并对已启用站点进行 全量采集
	logic.SL.ZeroCollect(-1)
	system.SuccessOnlyMsg("Đã đặt lại dữ liệu phim, vui lòng chờ thu thập hoàn tất", c)
}

// CoverFilmClass 重置覆盖影片分类信息
func CoverFilmClass(c *gin.Context) {
	// 执行分类采集, 覆盖当前分类信息
	if err := logic.SL.FilmClassCollect(); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đặt lại thông tin danh mục phim thành công", c)
}

// SpiderProgress 获取采集任务进度
func SpiderProgress(c *gin.Context) {
	system.Success(logic.SL.CollectProgress(), "Lấy tiến độ thu thập thành công", c)
}

// SpiderStop 请求结束指定站点的本次采集，已准入页面安全收尾。
func SpiderStop(c *gin.Context) {
	var req struct {
		Id        string `json:"id"`
		TaskToken string `json:"taskToken"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Id == "" || req.TaskToken == "" {
		system.Failed("Tham số không hợp lệ, định danh nguồn thu thập và tác vụ không được để trống", c)
		return
	}
	if err := spider.StopCollect(req.Id, req.TaskToken); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã yêu cầu dừng, đang chờ các trang đang xử lý hoàn tất", c)
}

// SpiderProgressDel 移除已结束的采集任务进度
func SpiderProgressDel(c *gin.Context) {
	if err := spider.RemoveProgress(c.Query("id"), c.Query("taskToken")); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã gỡ bỏ", c)
}

// DirectedSpider 采集指定的影片
func DirectedSpider(c *gin.Context) {

}

// SingleUpdateSpider 单一影片更新采集
func SingleUpdateSpider(c *gin.Context) {
	// 获取影片对应的唯一标识
	ids := c.Query("ids")
	if ids == "" {
		system.Failed("Tham số không hợp lệ, thiếu ID định danh nguồn", c)
		return
	}
	// 通过ID对指定影片进行同步更新
	logic.SL.SyncCollect(ids)
	system.SuccessOnlyMsg("Đã khởi động tác vụ cập nhật phim", c)
}

// 校验密码有效性
func verifyPassword(c *gin.Context, password string) bool {
	// 获取已登录的用户信息
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Thao tác thất bại, thông tin đăng nhập không hợp lệ", c)
		return false
	}
	// 从context中获取用户的登录信息
	uc := v.(*system.UserClaims)
	// 校验密码
	return logic.UL.VerifyUserPassword(uc.UserID, password)
}
