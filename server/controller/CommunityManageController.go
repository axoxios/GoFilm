package controller

import (
	"net/http"
	"server/logic"
	"server/model/system"

	"github.com/gin-gonic/gin"
)

// 以下接口统一挂载到 AuthToken + AdminOnly 的 /manage 路由组。
func ManageUsers(c *gin.Context) {
	page, ok := activityPage(c)
	if !ok {
		return
	}
	var filter logic.UserManageFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		system.Failed("Tham số lọc người dùng không hợp lệ", c)
		return
	}
	list, paging, err := logic.ListManagedUsers(filter, page.Current, page.PageSize)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(gin.H{"list": list, "paging": paging}, "Lấy danh sách người dùng thành công", c)
}

func ManageUserStatus(c *gin.Context) {
	actorID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req struct {
		ID     uint `json:"id"`
		Status *int `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Status == nil {
		system.Failed("Tham số trạng thái người dùng không hợp lệ", c)
		return
	}
	if err := logic.ChangeManagedUserStatus(actorID, req.ID, *req.Status); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã cập nhật trạng thái người dùng", c)
}

// ManageUserUpdate 修改用户昵称、邮箱与角色
func ManageUserUpdate(c *gin.Context) {
	actorID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req logic.ManagedUserUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("Tham số thông tin người dùng không hợp lệ", c)
		return
	}
	if err := logic.UpdateManagedUser(actorID, req); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã cập nhật thông tin người dùng", c)
}

func ManageUserDelete(c *gin.Context) {
	actorID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("Tham số người dùng không hợp lệ", c)
		return
	}
	if err := logic.DeleteManagedUser(actorID, req.ID); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã xóa người dùng", c)
}

func ManageComments(c *gin.Context) {
	page, ok := activityPage(c)
	if !ok {
		return
	}
	var filter logic.CommentManageFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		system.Failed("Tham số lọc bình luận không hợp lệ", c)
		return
	}
	list, paging, err := logic.ListManagedComments(filter, page.Current, page.PageSize)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(gin.H{"list": list, "paging": paging}, "Lấy danh sách bình luận thành công", c)
}

func ManageCommentDelete(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req commentDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("Tham số bình luận không hợp lệ", c)
		return
	}
	if err := logic.DeleteManagedComment(req.ID); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã xóa bình luận", c)
}
