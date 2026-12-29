package controller

import (
	"fmt"
	"net/http"
	"server/logic"
	"server/model/system"
	"server/plugin/spider"

	"github.com/gin-gonic/gin"
)

// 以下接口统一挂载到 AuthToken + AdminOnly 的 /manage 路由组。

// BatchFilmHits 后台工具: 按影片名称批量调整热度
func BatchFilmHits(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, logic.ActivityMaxBodyBytes)
	var req logic.HitsToolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		system.Failed("Tham số điều chỉnh độ phổ biến hàng loạt không hợp lệ", c)
		return
	}
	results, err := logic.TL.BatchFilmHits(req)
	if err != nil {
		system.Failed(fmt.Sprint("Điều chỉnh độ phổ biến hàng loạt thất bại: ", err), c)
		return
	}
	updated, missing, ambiguous := 0, 0, 0
	for _, r := range results {
		switch r.Status {
		case system.FilmHitsMissing:
			missing++
		case system.FilmHitsAmbiguous:
			ambiguous++
		default:
			updated++
		}
	}
	// 热度参与首页与榜单排序, 处理成功后清理首页缓存
	if updated > 0 {
		spider.ClearCache()
	}
	system.Success(gin.H{"list": results, "updated": updated, "missing": missing, "ambiguous": ambiguous}, "Đã xử lý độ phổ biến", c)
}
