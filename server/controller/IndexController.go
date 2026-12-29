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

// Index 首页数据
func Index(c *gin.Context) {
	// 获取首页所需数据
	data := logic.IL.IndexPage()
	system.Success(data, "Lấy dữ liệu trang chủ thành công", c)
}

// CategoriesInfo 分类信息获取
func CategoriesInfo(c *gin.Context) {
	//data := logic.IL.GetCategoryInfo()
	data := logic.IL.GetNavCategory()
	if data == nil || len(data) <= 0 {
		system.Failed("Chưa có thông tin danh mục", c)
		return
	}
	system.Success(data, "Lấy thông tin danh mục thành công", c)
}

// FilmDetail 影片详情信息查询
func FilmDetail(c *gin.Context) {
	// 获取请求参数
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		system.Failed("Yêu cầu không hợp lệ, tham số phim không hợp lệ", c)
		return
	}
	// 获取影片详情信息
	detail := logic.IL.GetFilmDetail(int64(id))
	// 获取相关推荐影片数据
	page := system.Page{Current: 0, PageSize: 14}
	relateMovie := logic.IL.RelateMovie(detail, &page)
	system.Success(gin.H{
		"detail": detail,
		"relate": relateMovie,
	}, "Lấy chi tiết phim thành công", c)
}

// FilmPlayInfo 影视播放页数据
func FilmPlayInfo(c *gin.Context) {
	// 获取请求参数
	id, err := strconv.Atoi(c.DefaultQuery("id", "0"))
	playFrom := c.DefaultQuery("playFrom", "")
	episode, err := strconv.Atoi(c.DefaultQuery("episode", "0"))
	if err != nil {
		system.Failed("Yêu cầu không hợp lệ, chưa có thông tin phim", c)
		return
	}
	// 获取影片详情信息
	detail := logic.IL.GetFilmDetail(int64(id))
	// 如果 playFrom 为空, 则设置默认播放源和默认影片数据
	if len(playFrom) <= 1 && len(detail.List) > 0 {
		playFrom = detail.List[0].Id
	}
	// 获取当前影片播放信息
	var currentPlay system.PlayItem
	for _, v := range detail.List {
		if v.Id == playFrom && episode >= 0 && episode < len(v.LinkList) {
			currentPlay = v.LinkList[episode]
		}
	}
	// 推荐影片信息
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

// SearchFilm 通过片名模糊匹配库存中的信息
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

// FilmTagSearch 通过tag获取满足条件的对应影片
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

	// 设置分页信息
	currentStr := c.DefaultQuery("current", "1")
	current, _ := strconv.Atoi(currentStr)
	page := system.Page{PageSize: 30, Current: current}
	// 获取当前分类Title
	title := logic.IL.GetPidCategory(params.Pid)
	if title == nil {
		system.Failed("Thông tin danh mục không tồn tại, vui lòng hoàn tất thu thập danh mục trước", c)
		return
	}
	// 返回对应信息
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

// FilmClassify  影片分类首页数据展示
func FilmClassify(c *gin.Context) {
	pidStr := c.DefaultQuery("Pid", "")
	if pidStr == "" {
		system.Failed("Lấy thông tin danh mục chính thất bại", c)
		return
	}
	// 1. 顶部Title数据
	pid, _ := strconv.ParseInt(pidStr, 10, 64)
	title := logic.IL.GetPidCategory(pid)
	// 2. 设置分页信息
	page := system.Page{PageSize: 21, Current: 1}
	// 3. 获取当前分类下的 最新上映, 排行榜, 最近更新 影片信息
	system.Success(gin.H{
		"title":   title,
		"content": logic.IL.GetFilmClassify(pid, &page),
	}, "Lấy thông tin phim theo danh mục thành công", c)
}

// IndexCacheDel 删除首页缓存数据
func IndexCacheDel(c *gin.Context) {
	// 删除首页缓存
	logic.IL.ClearIndexCache()
	system.SuccessOnlyMsg("Đã xóa dữ liệu bộ nhớ đệm trang chủ", c)
}

// RankList 热度榜单分页数据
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

// RankTop 首页热度榜单Top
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

// TopicList danh sách bộ sưu tập chuyên đề
func TopicList(c *gin.Context) {
	system.Success(system.GetTopics(), "Lấy danh sách chuyên đề thành công", c)
}

// TopicDetail chi tiết bộ sưu tập chuyên đề
func TopicDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		system.Failed("Tham số không hợp lệ, định dạng ID chuyên đề không đúng", c)
		return
	}
	topic := system.GetTopicById(uint(id))
	if topic == nil {
		system.Failed("Chuyên đề không tồn tại", c)
		return
	}
	system.Success(topic, "Lấy chi tiết chuyên đề thành công", c)
}
