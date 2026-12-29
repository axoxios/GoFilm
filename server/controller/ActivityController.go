package controller

import (
	"net/http"
	"server/config"
	"server/logic"
	"server/model/system"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type commentRequest struct {
	Mid     int64  `json:"mid,string"`
	Episode int    `json:"episode"`
	Content string `json:"content"`
}

type commentDeleteRequest struct {
	ID uint `json:"id"`
}
type favoriteRequest struct {
	Mid      int64 `json:"mid,string"`
	Favorite bool  `json:"favorite"`
}
type historyRequest struct {
	Mid          int64   `json:"mid,string"`
	SourceID     string  `json:"sourceId"`
	EpisodeIndex int     `json:"episodeIndex"`
	Episode      string  `json:"episode"`
	Progress     float64 `json:"progress"`
	Duration     float64 `json:"duration"`
}
type historyDeleteRequest struct {
	Mid int64 `json:"mid,string"`
}

func (r *commentRequest) UnmarshalJSON(data []byte) error {
	type plain commentRequest
	return system.UnmarshalMovieIDs(data, (*plain)(r), "mid")
}

func (r *favoriteRequest) UnmarshalJSON(data []byte) error {
	type plain favoriteRequest
	return system.UnmarshalMovieIDs(data, (*plain)(r), "mid")
}

func (r *historyRequest) UnmarshalJSON(data []byte) error {
	type plain historyRequest
	return system.UnmarshalMovieIDs(data, (*plain)(r), "mid")
}

func (r *historyDeleteRequest) UnmarshalJSON(data []byte) error {
	type plain historyDeleteRequest
	return system.UnmarshalMovieIDs(data, (*plain)(r), "mid")
}

func activityUserID(c *gin.Context) (uint, bool) {
	value, ok := c.Get(config.AuthUserClaims)
	claims, valid := value.(*system.UserClaims)
	if !ok || !valid || claims == nil || claims.UserID == 0 {
		system.CustomResult(http.StatusUnauthorized, system.SUCCESS, nil, "Chưa đăng nhập, vui lòng đăng nhập trước", c)
		return 0, false
	}
	return claims.UserID, true
}

func activityPage(c *gin.Context) (system.Page, bool) {
	current, err1 := strconv.Atoi(c.DefaultQuery("current", "1"))
	pageSize, err2 := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	page, err := logic.NormalizeActivityPage(current, pageSize)
	if err1 != nil || err2 != nil || err != nil {
		system.Failed("Tham số phân trang phải là số dương và mỗi trang không quá 50 mục", c)
		return system.Page{}, false
	}
	return page, true
}

func parseQueryMid(c *gin.Context) (int64, bool) {
	mid, err := strconv.ParseInt(strings.TrimSpace(c.Query("mid")), 10, 64)
	if err != nil || mid <= 0 {
		system.Failed("Tham số phim không hợp lệ", c)
		return 0, false
	}
	return mid, true
}

// Comments lists public comments grouped by movie and zero-based episode.
func Comments(c *gin.Context) {
	mid, ok := parseQueryMid(c)
	if !ok {
		return
	}
	episode, err := strconv.Atoi(c.DefaultQuery("episode", "0"))
	if err != nil || episode < 0 {
		system.Failed("Tham số tập phim không hợp lệ", c)
		return
	}
	page, ok := activityPage(c)
	if !ok {
		return
	}
	list, paging, err := logic.AL.ListComments(mid, episode, page.Current, page.PageSize)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(gin.H{"list": list, "paging": paging}, "Lấy bình luận thành công", c)
}

func UserCommentCreate(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req commentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if err := logic.AL.CreateComment(userID, req.Mid, req.Episode, req.Content); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đăng bình luận thành công", c)
}

func UserCommentDelete(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req commentDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		system.Failed("Tham số bình luận không hợp lệ", c)
		return
	}
	if err := logic.AL.DeleteComment(userID, req.ID); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Xóa bình luận thành công", c)
}

func UserFavoriteCheck(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	mid, ok := parseQueryMid(c)
	if !ok {
		return
	}
	favorite, err := logic.AL.FavoriteState(userID, mid)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(gin.H{"favorite": favorite}, "Lấy trạng thái yêu thích thành công", c)
}

func UserFavoriteSet(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req favoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	favorite, err := logic.AL.SetFavorite(userID, req.Mid, req.Favorite)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(gin.H{"favorite": favorite}, "Cập nhật trạng thái yêu thích thành công", c)
}

func UserFavorites(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	page, ok := activityPage(c)
	if !ok {
		return
	}
	list, paging, err := logic.AL.ListFavorites(userID, page.Current, page.PageSize)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(gin.H{"list": list, "paging": paging}, "Lấy danh sách yêu thích thành công", c)
}

func UserHistoryUpsert(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req historyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	item, err := logic.AL.UpsertHistory(userID, req.Mid, req.SourceID, req.EpisodeIndex, req.Episode, req.Progress, req.Duration)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(item, "Lưu lịch sử xem thành công", c)
}

func UserHistories(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	page, ok := activityPage(c)
	if !ok {
		return
	}
	list, paging, err := logic.AL.ListHistory(userID, page.Current, page.PageSize)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(gin.H{"list": list, "paging": paging}, "Lấy lịch sử xem thành công", c)
}

func UserHistoryFind(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	mid, ok := parseQueryMid(c)
	if !ok {
		return
	}
	item, err := logic.AL.FindHistory(userID, mid)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(item, "Lấy lịch sử xem thành công", c)
}

func UserHistoryDelete(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req historyDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Mid <= 0 {
		system.Failed("Tham số phim không hợp lệ", c)
		return
	}
	if err := logic.AL.DeleteHistory(userID, req.Mid); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Xóa lịch sử xem thành công", c)
}

func UserHistoryClear(c *gin.Context) {
	userID, ok := activityUserID(c)
	if !ok {
		return
	}
	if err := logic.AL.ClearHistory(userID); err != nil {
		system.Failed("Xóa toàn bộ lịch sử xem thất bại", c)
		return
	}
	system.SuccessOnlyMsg("Đã xóa toàn bộ lịch sử xem", c)
}
