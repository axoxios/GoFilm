package router

import (
	"net/http"
	"os"
	"path/filepath"
	"server/config"
	"server/controller"
	"server/plugin/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	r := gin.Default()
	r.Use(middleware.Cors())

	api := r.Group(`/api`)

	api.Static(config.FilmPictureUrlPath, config.FilmPictureUploadDir)

	api.GET(`/index`, controller.Index)
	api.GET(`/cache/del`, middleware.AuthToken(), middleware.AdminOnly(), controller.IndexCacheDel)
	api.GET(`/config/basic`, controller.SiteBasicConfig)
	api.GET(`/navCategory`, controller.CategoriesInfo)
	api.GET(`/filmDetail`, controller.FilmDetail)
	api.GET(`/filmPlayInfo`, controller.FilmPlayInfo)
	api.GET("/jlplayer/:site/preview/:id", controller.JuliangPlayer)
	api.POST("/jlplayer/:site/:action", controller.JuliangPlayer)
	api.GET(`/searchFilm`, controller.SearchFilm)
	api.GET(`/filmClassify`, controller.FilmClassify)
	api.GET(`/filmClassifySearch`, controller.FilmTagSearch)
	api.GET(`/rank`, controller.RankList)
	api.GET(`/rank/top`, controller.RankTop)
	api.GET(`/topic/list`, controller.TopicList)
	api.GET(`/topic/detail`, controller.TopicDetail)
	api.GET(`/comments`, controller.Comments)
	api.POST(`/login`, controller.Login)
	api.POST(`/user/login`, controller.MemberLogin)
	api.POST(`/user/register`, controller.MemberRegister)
	api.GET(`/user/info`, middleware.AuthToken(), controller.UserInfo)
	api.POST(`/user/profile`, middleware.AuthToken(), controller.UserProfileUpdate)
	api.GET(`/logout`, middleware.AuthToken(), controller.Logout)
	api.POST(`/changePassword`, middleware.AuthToken(), controller.UserPasswordChange)
	api.POST(`/user/comments`, middleware.AuthToken(), controller.UserCommentCreate)
	api.POST(`/user/comments/delete`, middleware.AuthToken(), controller.UserCommentDelete)
	api.GET(`/user/favorites/check`, middleware.AuthToken(), controller.UserFavoriteCheck)
	api.POST(`/user/favorites`, middleware.AuthToken(), controller.UserFavoriteSet)
	api.GET(`/user/favorites`, middleware.AuthToken(), controller.UserFavorites)
	api.POST(`/user/history`, middleware.AuthToken(), controller.UserHistoryUpsert)
	api.GET(`/user/history`, middleware.AuthToken(), controller.UserHistories)
	api.GET(`/user/history/find`, middleware.AuthToken(), controller.UserHistoryFind)
	api.POST(`/user/history/delete`, middleware.AuthToken(), controller.UserHistoryDelete)
	api.POST(`/user/history/clear`, middleware.AuthToken(), controller.UserHistoryClear)

	manageRoute := api.Group(`/manage`)
	manageRoute.Use(middleware.AuthToken(), middleware.AdminOnly())
	{
		manageRoute.GET(`/index`, controller.ManageIndex)

		sysConfig := manageRoute.Group(`/config`)
		{
			sysConfig.GET(`/basic`, controller.ManageSiteBasicConfig)
			sysConfig.POST(`/basic/update`, controller.UpdateSiteBasic)
			sysConfig.GET(`/basic/reset`, controller.ResetSiteBasic)
		}

		banner := manageRoute.Group(`banner`)
		{
			banner.GET(`/list`, controller.BannerList)
			banner.GET(`/find`, controller.BannerFind)
			banner.POST(`/add`, controller.BannerAdd)
			banner.POST(`/update`, controller.BannerUpdate)
			banner.GET(`/del`, controller.BannerDel)
		}

		topic := manageRoute.Group(`/topic`)
		{
			topic.GET(`/list`, controller.TopicManageList)
			topic.GET(`/find`, controller.TopicFind)
			topic.POST(`/add`, controller.TopicAdd)
			topic.POST(`/update`, controller.TopicUpdate)
			topic.GET(`/del`, controller.TopicDel)
		}

		userRoute := manageRoute.Group(`/user`)
		{
			userRoute.GET(`/info`, controller.UserInfo)
			userRoute.GET(`/list`, controller.ManageUsers)
			userRoute.POST(`/status`, controller.ManageUserStatus)
			userRoute.POST(`/update`, controller.ManageUserUpdate)
			userRoute.POST(`/delete`, controller.ManageUserDelete)
		}

		toolRoute := manageRoute.Group(`/tool`)
		{
			toolRoute.POST(`/hits`, controller.BatchFilmHits)
		}

		comments := manageRoute.Group(`/comments`)
		{
			comments.GET(`/list`, controller.ManageComments)
			comments.POST(`/delete`, controller.ManageCommentDelete)
		}

		collect := manageRoute.Group(`/collect`)
		{
			collect.GET(`/list`, controller.FilmSourceList)
			collect.GET(`/find`, controller.FindFilmSource)
			collect.POST(`/test`, controller.FilmSourceTest)
			collect.POST(`/add`, controller.FilmSourceAdd)
			collect.POST(`/update`, controller.FilmSourceUpdate)
			collect.POST(`/change`, controller.FilmSourceChange)
			collect.GET(`/del`, controller.FilmSourceDel)
			collect.GET(`/options`, controller.GetNormalFilmSource)
			collect.GET(`/category`, controller.CategoryMapping)
			collect.POST(`/category/save`, controller.CategoryMappingSave)
			collect.GET(`/category/init`, controller.CategoryLocalInit)

			collect.GET(`/record/list`, controller.FailureRecordList)
			collect.GET(`/record/retry`, controller.CollectRecover)
			collect.GET(`/record/retry/all`, controller.CollectRecoverAll)
			collect.GET(`/record/clear/done`, controller.ClearDoneRecord)
			collect.GET(`/record/clear/all`, controller.ClearAllRecord)

		}

		collectCron := manageRoute.Group(`/cron`)
		{
			collectCron.GET(`/list`, controller.FilmCronTaskList)
			collectCron.GET(`/find`, controller.GetFilmCronTask)
			collectCron.POST(`/add`, controller.FilmCronAdd)
			collectCron.POST(`/update`, controller.FilmCronUpdate)
			collectCron.POST(`/change`, controller.ChangeTaskState)
			collectCron.GET(`/del`, controller.DelFilmCron)
		}
		spiderRoute := manageRoute.Group(`/spider`)
		{
			spiderRoute.POST(`/start`, controller.StarSpider)
			spiderRoute.POST(`/stop`, controller.SpiderStop)
			spiderRoute.GET(`/progress`, controller.SpiderProgress)
			spiderRoute.GET(`/progress/del`, controller.SpiderProgressDel)
			spiderRoute.GET(`/zero`, controller.SpiderReset)
			spiderRoute.GET(`/clear`, controller.ClearAllFilm)
			spiderRoute.GET(`/update/single`, controller.SingleUpdateSpider)
			spiderRoute.GET(`/class/cover`, controller.CoverFilmClass)
		}
		filmRoute := manageRoute.Group(`/film`)
		{
			filmRoute.POST(`/add`, controller.FilmAdd)
			filmRoute.GET(`/detail`, controller.ManagedFilmDetail)
			filmRoute.POST(`/update`, controller.ManagedFilmUpdate)
			filmRoute.POST(`/batch`, controller.ManagedFilmBatch)
			filmRoute.GET(`/search/list`, controller.FilmSearchPage)
			filmRoute.GET(`/search/del`, controller.FilmDelete)

			filmRoute.GET(`/class/tree`, controller.FilmClassTree)
			filmRoute.GET(`/class/find`, controller.FindFilmClass)
			filmRoute.POST(`/class/update`, controller.UpdateFilmClass)
			filmRoute.GET(`/class/del`, controller.DelFilmClass)
		}

		fileRoute := manageRoute.Group(`/file`)
		{
			fileRoute.POST(`/upload`, controller.SingleUpload)
			fileRoute.GET(`/upload/multiple`, controller.MultipleUpload)
			fileRoute.GET(`/del`, controller.DelFile)
			fileRoute.GET(`/list`, controller.PhotoWall)
		}

	}

	setupWebStatic(r)

	return r
}

func setupWebStatic(r *gin.Engine) {
	dir := config.StaticDir
	index := filepath.Join(dir, "index.html")
	if _, err := os.Stat(index); err != nil {
		return
	}
	r.Static(`/assets`, filepath.Join(dir, "assets"))
	if _, err := os.Stat(filepath.Join(dir, "favicon.ico")); err == nil {
		r.StaticFile(`/favicon.ico`, filepath.Join(dir, "favicon.ico"))
	}
	r.NoRoute(func(c *gin.Context) {
		if c.Request.Method != http.MethodGet || len(c.Request.URL.Path) >= 5 && c.Request.URL.Path[:5] == "/api/" {
			c.JSON(http.StatusNotFound, gin.H{"code": -1, "msg": "API không tồn tại"})
			return
		}
		if c.Request.URL.Path != "/" {
			file := filepath.Join(dir, filepath.Clean(c.Request.URL.Path))
			if info, err := os.Stat(file); err == nil && !info.IsDir() {
				c.File(file)
				return
			}
		}
		c.File(index)
	})
}
