package controller

import (
	"server/logic"
	"server/model/system"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	StatusOk     = "ok"
	StatusFailed = "failed"
)

func Index(c *gin.Context) {
	data := logic.IL.IndexPage()
	system.Success(data, "Lấy dữ liệu trang chủ thành công", c)
}

func CategoriesInfo(c *gin.Context) {
	//data := logic.IL.GetCategoryInfo()
	data := logic.IL.GetNavCategory()
	if data == nil || len(data) <= 0 {
		system.Failed("Chưa có thông tin danh mục", c)
		return
	}
	system.Success(data, "Lấy thông tin danh mục thành công", c)
}

func FilmDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		system.Failed("Yêu cầu không hợp lệ, tham số phim không hợp lệ", c)
		return
	}
	detail := logic.IL.GetFilmDetail(int64(id))
	page := system.Page{Current: 0, PageSize: 14}
	relateMovie := logic.IL.RelateMovie(detail, &page)
	system.Success(gin.H{
		"detail": detail,
		"relate": relateMovie,
	}, "Lấy chi tiết phim thành công", c)
}

func FilmPlayInfo(c *gin.Context) {
	id, err := strconv.Atoi(c.DefaultQuery("id", "0"))
	playFrom := c.DefaultQuery("playFrom", "")
	episode, err := strconv.Atoi(c.DefaultQuery("episode", "0"))
	if err != nil {
		system.Failed("Yêu cầu không hợp lệ, chưa có thông tin phim", c)
		return
	}
	detail := logic.IL.GetFilmDetail(int64(id))
	if len(playFrom) <= 1 && len(detail.List) > 0 {
		playFrom = detail.List[0].Id
	}
	var currentPlay system.PlayItem
	for _, v := range detail.List {
		if v.Id == playFrom && episode >= 0 && episode < len(v.LinkList) {
			currentPlay = v.LinkList[episode]
		}
	}
	page := system.Page{Current: 0, PageSize: 14}
	relateMovie := logic.IL.RelateMovie(detail, &page)
	system.Success(gin.H{
		"detail":          detail,
		"current":         currentPlay,
		"currentPlayFrom": playFrom,
		"currentEpisode":  episode,
		"relate":          relateMovie,
	}, "Lấy thông tin phát phim thành công", c)
}

func SearchFilm(c *gin.Context) {
	keyword := c.DefaultQuery("keyword", "")
	currStr := c.DefaultQuery("current", "1")
	current, _ := strconv.Atoi(currStr)
	page := system.Page{PageSize: 10, Current: current}
	bl := logic.IL.SearchFilmInfo(strings.TrimSpace(keyword), &page)
	if page.Total <= 0 {
		system.Failed("Chưa có thông tin phim liên quan", c)
		return
	}

	system.Success(gin.H{"list": bl, "page": page}, "Tìm kiếm phim thành công", c)
}

func FilmTagSearch(c *gin.Context) {
	params := system.SearchTagsVO{}
	pidStr := c.DefaultQuery("Pid", "")
	cidStr := c.DefaultQuery("Category", "")
	yStr := c.DefaultQuery("Year", "")
	if pidStr == "" {
		system.Failed("Thiếu thông tin danh mục", c)
		return
	}
	params.Pid, _ = strconv.ParseInt(pidStr, 10, 64)
	params.Cid, _ = strconv.ParseInt(cidStr, 10, 64)
	params.Plot = c.DefaultQuery("Plot", "")
	params.Area = c.DefaultQuery("Area", "")
	params.Language = c.DefaultQuery("Language", "")
	params.Year, _ = strconv.ParseInt(yStr, 10, 64)
	params.Sort = c.DefaultQuery("Sort", "update_stamp")

	currentStr := c.DefaultQuery("current", "1")
	current, _ := strconv.Atoi(currentStr)
	page := system.Page{PageSize: 30, Current: current}
	title := logic.IL.GetPidCategory(params.Pid)
	if title == nil {
		system.Failed("Thông tin danh mục không tồn tại, vui lòng hoàn tất thu thập danh mục trước", c)
		return
	}
	system.Success(gin.H{
		"title":  title.Category,
		"list":   logic.IL.GetFilmsByTags(params, &page),
		"search": logic.IL.SearchTags(params.Pid),
		"params": map[string]string{
			"Pid":      pidStr,
			"Category": cidStr,
			"Plot":     params.Plot,
			"Area":     params.Area,
			"Language": params.Language,
			"Year":     yStr,
			"Sort":     params.Sort,
		},
		"page": page,
	}, "Lấy dữ liệu phim theo danh mục thành công", c)
}

func FilmClassify(c *gin.Context) {
	pidStr := c.DefaultQuery("Pid", "")
	if pidStr == "" {
		system.Failed("Lấy thông tin danh mục chính thất bại", c)
		return
	}
	pid, _ := strconv.ParseInt(pidStr, 10, 64)
	title := logic.IL.GetPidCategory(pid)
	page := system.Page{PageSize: 21, Current: 1}
	system.Success(gin.H{
		"title":   title,
		"content": logic.IL.GetFilmClassify(pid, &page),
	}, "Lấy thông tin phim theo danh mục thành công", c)
}

func IndexCacheDel(c *gin.Context) {
	logic.IL.ClearIndexCache()
	system.SuccessOnlyMsg("Đã xóa dữ liệu bộ nhớ đệm trang chủ", c)
}

func RankList(c *gin.Context) {
	period := strings.ToLower(c.DefaultQuery("period", "week"))
	if period != "week" && period != "month" {
		period = "week"
	}
	current, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "30"))
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 30
	}
	if current <= 0 {
		current = 1
	}
	page := system.Page{PageSize: pageSize, Current: current}
	system.Success(logic.IL.RankList(period, &page), "Lấy dữ liệu bảng xếp hạng thành công", c)
}

func RankTop(c *gin.Context) {
	period := strings.ToLower(c.DefaultQuery("period", "week"))
	if period != "week" && period != "month" {
		period = "week"
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	page := system.Page{Current: 1, PageSize: limit}
	data := logic.IL.RankList(period, &page)
	system.Success(gin.H{"rank": data["rank"], "list": data["list"], "period": period},
		"Lấy dữ liệu bảng xếp hạng thành công", c)
}

func TopicList(c *gin.Context) {
	system.Success(system.GetTopics(), "Lấy danh sách chủ đề thành công", c)
}

func TopicDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		system.Failed("Tham số không hợp lệ, định dạng ID chủ đề không đúng", c)
		return
	}
	topic := system.GetTopicById(uint(id))
	if topic == nil {
		system.Failed("Chủ đề không tồn tại", c)
		return
	}
	system.Success(topic, "Lấy chi tiết chủ đề thành công", c)
}
