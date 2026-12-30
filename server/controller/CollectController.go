package controller

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/logic"
	"server/model/system"
	"server/plugin/spider"
	"strconv"
	"time"
)


func FilmSourceList(c *gin.Context) {
	system.Success(logic.CollectL.GetFilmSourceList(), "Lấy thông tin nguồn thu thập phim thành công", c)
	return
}

func FindFilmSource(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		system.Failed("Tham số không hợp lệ, định danh nguồn thu thập không được để trống", c)
		return
	}
	fs := logic.CollectL.GetFilmSource(id)
	if fs == nil {
		system.Failed("Dữ liệu không hợp lệ, thông tin nguồn thu thập không tồn tại", c)
		return
	}
	system.Success(fs, "Tìm chi tiết nguồn thu thập thành công", c)
}

func FilmSourceAdd(c *gin.Context) {
	var s = system.FilmSource{}
	if err := c.ShouldBindJSON(&s); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if err := validFilmSource(s); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	if s.SyncPictures && (s.Grade == system.SlaveCollect) {
		system.Failed("Trang phụ không thể bật tính năng đồng bộ hình ảnh", c)
		return
	}
	if err := spider.CollectApiTest(s); err != nil {
		system.Failed("Kiểm tra API nguồn thất bại, vui lòng xác nhận API hợp lệ rồi mới thêm: "+err.Error(), c)
		return
	}
	if err := logic.CollectL.SaveFilmSource(s); err != nil {
		system.Failed(fmt.Sprint("Thêm nguồn thu thập thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Thêm thành công", c)
}

func FilmSourceUpdate(c *gin.Context) {
	var s = system.FilmSource{}
	if err := c.ShouldBindJSON(&s); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if err := validFilmSource(s); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	if s.SyncPictures && (s.Grade == system.SlaveCollect) {
		system.Failed("Trang phụ không thể bật tính năng đồng bộ hình ảnh", c)
		return
	}
	if s.Id == "" {
		system.Failed("Tham số không hợp lệ, định danh nguồn thu thập không được để trống", c)
		return
	}
	fs := logic.CollectL.GetFilmSource(s.Id)
	if fs == nil {
		system.Failed("Dữ liệu không hợp lệ, thông tin nguồn thu thập không tồn tại", c)
		return
	}
	if fs.Uri != s.Uri || fs.ResultModel != s.ResultModel {
		if err := spider.CollectApiTest(s); err != nil {
			system.Failed("Kiểm tra API nguồn thất bại, vui lòng xác nhận API dữ liệu đã cập nhật có hợp lệ hay không: "+err.Error(), c)
			return
		}
	}
	if err := logic.CollectL.UpdateFilmSource(s); err != nil {
		system.Failed(fmt.Sprint("Cập nhật nguồn thu thập thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Cập nhật thành công", c)
}

func FilmSourceChange(c *gin.Context) {
	var s = system.FilmSource{}
	if err := c.ShouldBindJSON(&s); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if s.Id == "" {
		system.Failed("Tham số không hợp lệ, định danh nguồn thu thập không được để trống", c)
		return
	}
	fs := logic.CollectL.GetFilmSource(s.Id)
	if fs == nil {
		system.Failed("Dữ liệu không hợp lệ, thông tin nguồn thu thập không tồn tại", c)
		return
	}
	if s.SyncPictures && (fs.Grade == system.SlaveCollect) {
		system.Failed("Trang phụ không thể bật tính năng đồng bộ hình ảnh", c)
		return
	}
	if s.State != fs.State || s.SyncPictures != fs.SyncPictures {
		s := system.FilmSource{Id: fs.Id, Name: fs.Name, Uri: fs.Uri, ResultModel: fs.ResultModel,
			Grade: fs.Grade, SyncPictures: s.SyncPictures, CollectType: fs.CollectType, State: s.State, Interval: fs.Interval}
		if err := logic.CollectL.UpdateFilmSource(s); err != nil {
			system.Failed(fmt.Sprint("Cập nhật nguồn thu thập thất bại: ", err.Error()), c)
			return
		}
	}
	system.SuccessOnlyMsg("Cập nhật thành công", c)
}

func FilmSourceDel(c *gin.Context) {
	id := c.Query("id")
	if len(id) <= 0 {
		system.Failed("ID nguồn thu thập không được để trống", c)
		return
	}
	if err := logic.CollectL.DelFilmSource(id); err != nil {
		system.Failed("Xóa nguồn thu thập thất bại", c)
		return
	}
	system.SuccessOnlyMsg("Xóa thành công", c)
}

func CategoryMapping(c *gin.Context) {
	vo, err := logic.CollectL.GetCategoryMapping(c.Query("id"))
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(vo, "Lấy ánh xạ danh mục thành công", c)
}

func CategoryMappingSave(c *gin.Context) {
	var req struct {
		Id    string                `json:"id"`
		Rules []system.CategoryRule `json:"rules"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if err := logic.CollectL.SaveCategoryMapping(req.Id, req.Rules); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã lưu ánh xạ danh mục", c)
}

func CategoryLocalInit(c *gin.Context) {
	if err := logic.CollectL.InitLocalCategory(c.Query("id")); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Khởi tạo danh mục của trang thành công", c)
}

func FilmSourceTest(c *gin.Context) {
	var s = system.FilmSource{}
	if err := c.ShouldBindJSON(&s); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if err := validFilmSource(s); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	if err := spider.CollectApiTest(s); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Kiểm tra thành công", c)
}

func GetNormalFilmSource(c *gin.Context) {
	var l []system.FilmTaskOptions
	for _, v := range logic.CollectL.GetFilmSourceList() {
		if v.State {
			l = append(l, system.FilmTaskOptions{Id: v.Id, Name: v.Name})
		}
	}
	system.Success(l, "Lấy thông tin nguồn phim thành công", c)
}


func FailureRecordList(c *gin.Context) {
	var params = system.RecordRequestVo{Paging: &system.Page{}}
	var err error
	params.OriginId = c.DefaultQuery("originId", "")
	//params.CollectType, err = strconv.Atoi(c.DefaultQuery("collectType", "-1"))
	params.Hour, err = strconv.Atoi(c.DefaultQuery("hour", "0"))
	params.Status, err = strconv.Atoi(c.DefaultQuery("status", "-1"))

	begin := c.DefaultQuery("beginTime", "")
	if begin != "" {
		beginTime, e := time.ParseInLocation(time.DateTime, begin, time.Local)
		if e != nil {
			system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số yêu cầu không hợp lệ", c)
			return
		}
		params.BeginTime = beginTime
	}
	end := c.DefaultQuery("endTime", "")
	if end != "" {
		endTime, e := time.ParseInLocation(time.DateTime, end, time.Local)
		if e != nil {
			system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số yêu cầu không hợp lệ", c)
			return
		}
		params.EndTime = endTime
	}

	params.Paging.Current, err = strconv.Atoi(c.DefaultQuery("current", "1"))
	params.Paging.PageSize, err = strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if err != nil {
		system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số phân trang không hợp lệ", c)
		return
	}
	if params.Paging.PageSize <= 0 || params.Paging.PageSize > 500 {
		params.Paging.PageSize = 10
	}

	options := logic.CollectL.GetRecordOptions()

	list := logic.CollectL.GetRecordList(params)
	system.Success(gin.H{"params": params, "list": list, "options": options}, "Lấy thông tin phim theo trang thành công", c)
}

func CollectRecover(c *gin.Context) {
	id, err := strconv.Atoi(c.DefaultQuery("id", "0"))
	if err != nil && id != 0 {
		system.Failed("Khởi động thu thập lại thất bại, tham số ID bản ghi thu thập không hợp lệ", c)
		return
	}
	err = logic.CollectL.CollectRecover(id)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã khởi động thu thập lại, vui lòng không thao tác lại", c)
}

func CollectRecoverAll(c *gin.Context) {
	logic.CollectL.RecoverAll()
	system.SuccessOnlyMsg("Đã khởi động tác vụ khôi phục", c)
}

func ClearDoneRecord(c *gin.Context) {
	logic.CollectL.ClearDoneRecord()
	system.SuccessOnlyMsg("Đã xóa các bản ghi đã xử lý xong", c)
}

func ClearAllRecord(c *gin.Context) {
	logic.CollectL.ClearAllRecord()
	system.SuccessOnlyMsg("Đã xóa toàn bộ bản ghi thu thập lỗi", c)
}
