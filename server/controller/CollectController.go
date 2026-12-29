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

// ------------------------------------------------------ Thu thập phim ------------------------------------------------------

// FilmSourceList 采集站点信息
func FilmSourceList(c *gin.Context) {
	system.Success(logic.CollectL.GetFilmSourceList(), "Lấy thông tin nguồn thu thập phim thành công", c)
	return
}

// FindFilmSource 通过ID返回对应的资源站数据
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

// FilmSourceAdd 添加采集源
func FilmSourceAdd(c *gin.Context) {
	var s = system.FilmSource{}
	// 获取请求参数
	if err := c.ShouldBindJSON(&s); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	// 校验必要参数
	if err := validFilmSource(s); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	// 如果采集站开启图片同步, 且采集站为附属站点则返回错误提示
	if s.SyncPictures && (s.Grade == system.SlaveCollect) {
		system.Failed("Trang phụ không thể bật tính năng đồng bộ hình ảnh", c)
		return
	}
	// 执行 spider
	if err := spider.CollectApiTest(s); err != nil {
		system.Failed("Kiểm tra API nguồn thất bại, vui lòng xác nhận API hợp lệ rồi mới thêm: "+err.Error(), c)
		return
	}
	// 测试通过后将资源站信息添加到list
	if err := logic.CollectL.SaveFilmSource(s); err != nil {
		system.Failed(fmt.Sprint("Thêm nguồn thu thập thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Thêm thành công", c)
}

// FilmSourceUpdate 采集站点信息更新
func FilmSourceUpdate(c *gin.Context) {
	var s = system.FilmSource{}
	// 获取请求参数
	if err := c.ShouldBindJSON(&s); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	// 校验必要参数
	if err := validFilmSource(s); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	// 如果采集站开启图片同步, 且采集站为附属站点则返回错误提示
	if s.SyncPictures && (s.Grade == system.SlaveCollect) {
		system.Failed("Trang phụ không thể bật tính năng đồng bộ hình ảnh", c)
		return
	}
	// 校验Id信息是否为空
	if s.Id == "" {
		system.Failed("Tham số không hợp lệ, định danh nguồn thu thập không được để trống", c)
		return
	}
	fs := logic.CollectL.GetFilmSource(s.Id)
	if fs == nil {
		system.Failed("Dữ liệu không hợp lệ, thông tin nguồn thu thập không tồn tại", c)
		return
	}
	// 接口地址或格式变更都必须按新的配置验证。
	if fs.Uri != s.Uri || fs.ResultModel != s.ResultModel {
		// 执行 spider
		if err := spider.CollectApiTest(s); err != nil {
			system.Failed("Kiểm tra API nguồn thất bại, vui lòng xác nhận API dữ liệu đã cập nhật có hợp lệ hay không: "+err.Error(), c)
			return
		}
	}
	// 更新资源站信息
	if err := logic.CollectL.UpdateFilmSource(s); err != nil {
		system.Failed(fmt.Sprint("Cập nhật nguồn thu thập thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Cập nhật thành công", c)
}

// FilmSourceChange 采集站点状态变更
func FilmSourceChange(c *gin.Context) {
	var s = system.FilmSource{}
	// 获取请求参数
	if err := c.ShouldBindJSON(&s); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	if s.Id == "" {
		system.Failed("Tham số không hợp lệ, định danh nguồn thu thập không được để trống", c)
		return
	}
	// 查找对应的资源站点信息
	fs := logic.CollectL.GetFilmSource(s.Id)
	if fs == nil {
		system.Failed("Dữ liệu không hợp lệ, thông tin nguồn thu thập không tồn tại", c)
		return
	}
	// 如果采集站开启图片同步, 且采集站为附属站点则返回错误提示
	if s.SyncPictures && (fs.Grade == system.SlaveCollect) {
		system.Failed("Trang phụ không thể bật tính năng đồng bộ hình ảnh", c)
		return
	}
	if s.State != fs.State || s.SyncPictures != fs.SyncPictures {
		// 执行更新操作
		s := system.FilmSource{Id: fs.Id, Name: fs.Name, Uri: fs.Uri, ResultModel: fs.ResultModel,
			Grade: fs.Grade, SyncPictures: s.SyncPictures, CollectType: fs.CollectType, State: s.State, Interval: fs.Interval}
		// 更新资源站信息
		if err := logic.CollectL.UpdateFilmSource(s); err != nil {
			system.Failed(fmt.Sprint("Cập nhật nguồn thu thập thất bại: ", err.Error()), c)
			return
		}
	}
	system.SuccessOnlyMsg("Cập nhật thành công", c)
}

// FilmSourceDel 采集站点删除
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

// CategoryMapping 获取采集站分类映射
func CategoryMapping(c *gin.Context) {
	vo, err := logic.CollectL.GetCategoryMapping(c.Query("id"))
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.Success(vo, "Lấy ánh xạ danh mục thành công", c)
}

// CategoryMappingSave 保存采集站分类映射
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

// CategoryLocalInit 使用采集站分类初始化本站分类
func CategoryLocalInit(c *gin.Context) {
	if err := logic.CollectL.InitLocalCategory(c.Query("id")); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Khởi tạo danh mục của trang thành công", c)
}

// FilmSourceTest 测试影视站点数据是否可用
func FilmSourceTest(c *gin.Context) {
	var s = system.FilmSource{}
	// 获取请求参数
	if err := c.ShouldBindJSON(&s); err != nil {
		system.Failed("Tham số yêu cầu không hợp lệ", c)
		return
	}
	// 校验必要参数
	if err := validFilmSource(s); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	// 执行 spider
	if err := spider.CollectApiTest(s); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Kiểm tra thành công", c)
}

// GetNormalFilmSource 获取状态为启用的采集站信息
func GetNormalFilmSource(c *gin.Context) {
	// 获取所有的采集站信息
	var l []system.FilmTaskOptions
	for _, v := range logic.CollectL.GetFilmSourceList() {
		if v.State {
			l = append(l, system.FilmTaskOptions{Id: v.Id, Name: v.Name})
		}
	}
	system.Success(l, "Lấy thông tin nguồn phim thành công", c)
}

// ------------------------------------------------------ Bản ghi thu thập thất bại ------------------------------------------------------

// FailureRecordList 失效采集记录分页数据
func FailureRecordList(c *gin.Context) {
	// 数据返回对象
	var params = system.RecordRequestVo{Paging: &system.Page{}}
	var err error
	// 获取筛选条件
	params.OriginId = c.DefaultQuery("originId", "")
	//params.CollectType, err = strconv.Atoi(c.DefaultQuery("collectType", "-1"))
	params.Hour, err = strconv.Atoi(c.DefaultQuery("hour", "0"))
	params.Status, err = strconv.Atoi(c.DefaultQuery("status", "-1"))

	// 处理时间参数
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

	// 分页参数
	params.Paging.Current, err = strconv.Atoi(c.DefaultQuery("current", "1"))
	params.Paging.PageSize, err = strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if err != nil {
		system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số phân trang không hợp lệ", c)
		return
	}
	// 如果分页数据超出指定范围则设置为默认值
	if params.Paging.PageSize <= 0 || params.Paging.PageSize > 500 {
		params.Paging.PageSize = 10
	}

	// 条件筛选select选项参数
	options := logic.CollectL.GetRecordOptions()

	// 获取满足条件的分页数据
	list := logic.CollectL.GetRecordList(params)
	system.Success(gin.H{"params": params, "list": list, "options": options}, "Lấy thông tin phim theo trang thành công", c)
}

// CollectRecover 对失败的采集进行处理
func CollectRecover(c *gin.Context) {
	// 获取记录id
	id, err := strconv.Atoi(c.DefaultQuery("id", "0"))
	if err != nil && id != 0 {
		system.Failed("Khởi động thu thập lại thất bại, tham số ID bản ghi thu thập không hợp lệ", c)
		return
	}
	// 通过记录id对失败的采集进行恢复重试操作
	err = logic.CollectL.CollectRecover(id)
	if err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã khởi động thu thập lại, vui lòng không thao tác lại", c)
}

// CollectRecoverAll 恢复采集-全量
func CollectRecoverAll(c *gin.Context) {
	// 重新采集表中所有失败记录
	logic.CollectL.RecoverAll()
	system.SuccessOnlyMsg("Đã khởi động tác vụ khôi phục", c)
}

// ClearDoneRecord 清理已处理的记录
func ClearDoneRecord(c *gin.Context) {
	// 删除表中已处理完成的记录
	logic.CollectL.ClearDoneRecord()
	system.SuccessOnlyMsg("Đã xóa các bản ghi đã xử lý xong", c)
}

// ClearAllRecord 删除所有记录
func ClearAllRecord(c *gin.Context) {
	// cắt ngắn (truncate) bảng bản ghi thu thập thất bại
	logic.CollectL.ClearAllRecord()
	system.SuccessOnlyMsg("Đã xóa toàn bộ bản ghi thu thập lỗi", c)
}
