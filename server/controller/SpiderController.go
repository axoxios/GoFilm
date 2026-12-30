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
	if err = logic.SL.StartCollect(id, h); err != nil {
		system.Failed(fmt.Sprint("Khởi động tác vụ thu thập thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Đã khởi động tác vụ thu thập", c)
}

func StarSpider(c *gin.Context) {
	var cp system.CollectParams
	if err := c.ShouldBindJSON(&cp); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if cp.Time == 0 {
		system.Failed("Khởi động thu thập thất bại, khoảng thời gian thu thập không được bằng 0", c)
		return
	}
	if cp.Batch {
		if cp.Ids == nil || len(cp.Ids) <= 0 {
			system.Failed("Khởi động thu thập hàng loạt thất bại, thông tin nguồn thu thập liên quan đang trống", c)
			return
		}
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
	system.SuccessOnlyMsg("Đã khởi động tác vụ thu thập", c)
}

func ClearAllFilm(c *gin.Context) {
	pwd := c.DefaultQuery("password", "")
	if !verifyPassword(c, pwd) {
		system.Failed("Đặt lại thất bại, xác minh khóa bí mật không thành công", c)
		return
	}
	logic.SL.ClearFilms()
	system.SuccessOnlyMsg("Đã xóa dữ liệu phim", c)
}

func SpiderReset(c *gin.Context) {
	pwd := c.DefaultQuery("password", "")
	if !verifyPassword(c, pwd) {
		system.Failed("Đặt lại thất bại, xác minh mật khẩu không thành công", c)
		return
	}
	logic.SL.ZeroCollect(-1)
	system.SuccessOnlyMsg("Đã đặt lại dữ liệu phim, vui lòng chờ thu thập hoàn tất", c)
}

func CoverFilmClass(c *gin.Context) {
	if err := logic.SL.FilmClassCollect(); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đặt lại thông tin danh mục phim thành công", c)
}

func SpiderProgress(c *gin.Context) {
	system.Success(logic.SL.CollectProgress(), "Lấy tiến độ thu thập thành công", c)
}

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

func SpiderProgressDel(c *gin.Context) {
	if err := spider.RemoveProgress(c.Query("id"), c.Query("taskToken")); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã gỡ bỏ", c)
}

func DirectedSpider(c *gin.Context) {

}

func SingleUpdateSpider(c *gin.Context) {
	ids := c.Query("ids")
	if ids == "" {
		system.Failed("Tham số không hợp lệ, thiếu ID định danh nguồn", c)
		return
	}
	logic.SL.SyncCollect(ids)
	system.SuccessOnlyMsg("Đã khởi động tác vụ cập nhật phim", c)
}

func verifyPassword(c *gin.Context, password string) bool {
	v, ok := c.Get(config.AuthUserClaims)
	if !ok {
		system.Failed("Thao tác thất bại, thông tin đăng nhập không hợp lệ", c)
		return false
	}
	uc := v.(*system.UserClaims)
	return logic.UL.VerifyUserPassword(uc.UserID, password)
}
