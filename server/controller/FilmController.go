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

func FilmSearchPage(c *gin.Context) {
	var s = system.SearchVo{Paging: &system.Page{}}
	var err error
	s.Name = c.DefaultQuery("name", "")
	s.Pid, err = strconv.ParseInt(c.DefaultQuery("pid", "0"), 10, 64)
	if err != nil {
		system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số yêu cầu không hợp lệ", c)
		return
	}
	s.Cid, err = strconv.ParseInt(c.DefaultQuery("cid", "0"), 10, 64)
	if err != nil {
		system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số yêu cầu không hợp lệ", c)
		return
	}
	s.Plot = c.DefaultQuery("plot", "")
	s.Area = c.DefaultQuery("area", "")
	s.Language = c.DefaultQuery("language", "")
	year := c.DefaultQuery("year", "")
	if year == "" {
		s.Year = 0
	} else {
		s.Year, err = strconv.ParseInt(year, 10, 64)
		if err != nil {
			system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số yêu cầu không hợp lệ", c)
			return
		}
	}

	s.Remarks = c.DefaultQuery("remarks", "")
	begin := c.DefaultQuery("beginTime", "")
	if begin == "" {
		s.BeginTime = 0
	} else {
		beginTime, e := time.ParseInLocation(time.DateTime, begin, time.Local)
		if e != nil {
			system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số yêu cầu không hợp lệ", c)
			return
		}
		s.BeginTime = beginTime.Unix()
	}
	end := c.DefaultQuery("endTime", "")
	if end == "" {
		s.EndTime = 0
	} else {
		endTime, e := time.ParseInLocation(time.DateTime, end, time.Local)
		if e != nil {
			system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số yêu cầu không hợp lệ", c)
			return
		}
		s.EndTime = endTime.Unix()
	}

	s.Paging.Current, err = strconv.Atoi(c.DefaultQuery("current", "1"))
	s.Paging.PageSize, err = strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if s.Paging.PageSize <= 0 || s.Paging.PageSize > 500 {
		s.Paging.PageSize = 10
	}
	if err != nil {
		system.Failed("Lấy dữ liệu phim theo trang thất bại, tham số yêu cầu không hợp lệ", c)
		return
	}
	options := logic.FL.GetSearchOptions()
	sl := logic.FL.GetFilmPage(s)
	system.Success(gin.H{
		"params":  s,
		"list":    sl,
		"options": options,
	}, "Lấy thông tin phim theo trang thành công", c)
}

func FilmAdd(c *gin.Context) {
	var fd = system.FilmDetailVo{}
	if err := c.ShouldBindJSON(&fd); err != nil {
		system.Failed("Thêm phim thất bại, tham số phim không hợp lệ", c)
		return
	}

	if err := logic.FL.SaveFilmDetail(fd); err != nil {
		system.Failed(fmt.Sprint("Thêm phim thất bại, lỗi khi lưu thông tin phim: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Thêm thông tin phim thành công", c)
}

func FilmDelete(c *gin.Context) {
	idStr := c.DefaultQuery("id", "")
	if idStr == "" {
		system.Failed("Xóa thất bại, thiếu tham số ID", c)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		system.Failed("Xóa thất bại, kiểu tham số không hợp lệ", c)
		return
	}
	if err = logic.FL.DelFilm(id); err != nil {
		system.Failed(fmt.Sprintln("Xóa thất bại: ", err.Error()), c)
		return
	}
	system.SuccessOnlyMsg("Xóa phim thành công", c)
}


func FilmClassTree(c *gin.Context) {
	tree := logic.FL.GetFilmClassTree()
	system.Success(tree, "Lấy thông tin danh mục phim thành công", c)
	return
}

func FindFilmClass(c *gin.Context) {
	idStr := c.DefaultQuery("id", "")
	if idStr == "" {
		system.Failed("Lấy thông tin danh mục phim thất bại, ID danh mục không được để trống", c)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		system.Failed("Lấy thông tin danh mục phim thất bại, định dạng ID danh mục không hợp lệ", c)
		return
	}
	class := logic.FL.GetFilmClassById(id)
	if class == nil {
		system.Failed("Lấy thông tin danh mục phim thất bại, thông tin danh mục không tồn tại", c)
		return
	}
	system.Success(class, "Tìm thông tin danh mục thành công", c)
}

func UpdateFilmClass(c *gin.Context) {
	var class = system.CategoryTree{}
	if err := c.ShouldBindJSON(&class); err != nil {
		system.Failed("Cập nhật thất bại, tham số yêu cầu không hợp lệ", c)
		return
	}
	if class.Id == 0 {
		system.Failed("Cập nhật thất bại, thiếu ID danh mục", c)
		return
	}
	if err := logic.FL.UpdateClass(class); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	spider.ClearCache()
	system.SuccessOnlyMsg("Cập nhật thông tin danh mục phim thành công", c)
}

func DelFilmClass(c *gin.Context) {
	idStr := c.DefaultQuery("id", "")
	if idStr == "" {
		system.Failed("Lấy thông tin danh mục phim thất bại, ID danh mục không được để trống", c)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		system.Failed("Lấy thông tin danh mục phim thất bại, định dạng ID danh mục không hợp lệ", c)
		return
	}
	if err = logic.FL.DelClass(id); err != nil {
		system.Failed(err.Error(), c)
		return
	}
	system.SuccessOnlyMsg("Đã xóa danh mục hiện tại", c)
}
