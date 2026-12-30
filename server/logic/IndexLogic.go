package logic

import (
	"fmt"
	"server/config"
	"server/model/system"
	"server/plugin/cache"
	"server/plugin/common/util"
	"server/plugin/spider"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)


type IndexLogic struct {
}

var IL = &IndexLogic{}

func (i *IndexLogic) IndexPage() map[string]interface{} {
	info, _ := cache.Remember("home", 5*time.Minute, func() (map[string]interface{}, error) {
		return i.loadIndexPage(), nil
	})
	return info
}

func (i *IndexLogic) loadIndexPage() map[string]interface{} {
	var Info map[string]interface{}
	if !cache.Enabled() {
		Info = system.GetCacheData(config.IndexCacheKey)
		if Info != nil {
			return Info
		}
	}
	Info = make(map[string]interface{})
	tree := system.CategoryTree{Category: &system.Category{Id: 0, Name: "Danh mục"}}
	sysTree := system.GetCategoryTree()
	for _, c := range sysTree.Children {
		if c.Show {
			tree.Children = append(tree.Children, c)
		}
	}
	Info["category"] = tree
	const size = 14
	rank := system.GetRankTop("week", size)
	latest := system.HomeMovieIDs(nil, size)
	all := append([]int64(nil), latest...)
	trending := make([]int64, 0, len(rank))
	for _, row := range rank {
		trending = append(trending, row.Mid)
	}
	all = append(all, trending...)
	categories := make([][]int64, len(tree.Children))
	for j, c := range tree.Children {
		categories[j] = system.HomeMovieIDs(c, size)
		all = append(all, categories[j]...)
	}
	films := system.BasicInfoMap(all)
	var list []map[string]interface{}
	for j, c := range tree.Children {
		page := system.Page{PageSize: size, Current: 1}
		var hotMovies []system.SearchInfo
		if c.Children != nil {
			hotMovies = system.GetHotMovieByPid(c.Id, &page)
		} else {
			hotMovies = system.GetHotMovieByCid(c.Id, &page)
		}
		list = append(list, map[string]interface{}{"nav": c, "movies": films.Ordered(categories[j]), "hot": hotMovies})
	}
	Info["content"] = list
	Info["banners"] = system.GetBanners()
	Info["trending"] = films.Ordered(trending)
	Info["newArrivals"] = films.Ordered(latest)
	Info["rank"] = rank[:min(len(rank), config.DefaultRankSize)]
	Info["topics"] = system.GetTopics()
	if !cache.Enabled() {
		system.DataCache(config.IndexCacheKey, Info)
	}
	return Info
}

func (i *IndexLogic) loadRankList(period string, page *system.Page) map[string]interface{} {
	sl := system.GetRankList(period, page)
	ids := make([]int64, 0, len(sl))
	for _, s := range sl {
		ids = append(ids, s.Mid)
	}
	return map[string]interface{}{
		"list":   system.GetBasicInfoByIds(ids),
		"rank":   sl,
		"page":   page,
		"period": period,
	}
}

func (i *IndexLogic) ClearIndexCache() {
	spider.ClearCache()
}

func (i *IndexLogic) GetFilmDetail(id int64) system.MovieDetailVo {
	detail := system.GetDetailByMid(id)
	ml := multipleSource(&detail)
	return system.ConvertMovieDetailVo(detail, ml)
}

func (i *IndexLogic) GetCategoryInfo() gin.H {
	nav := gin.H{}
	tree := system.GetCategoryTree()
	for _, t := range tree.Children {
		if t.Category == nil {
			continue
		}
		switch t.Category.Name {
		case "动漫", "动漫片", "Anime", "Hoạt hình":
			nav["cartoon"] = t
		case "电影", "电影片", "Phim", "Phim lẻ":
			nav["film"] = t
		case "连续剧", "电视剧", "Phim bộ":
			nav["tv"] = t
		case "综艺", "综艺片", "Chương trình tạp kỹ", "Tạp kỹ", "Show truyền hình":
			nav["variety"] = t
		}
	}
	return nav
}

func (i *IndexLogic) GetNavCategory() []*system.CategoryTree {
	tree := system.GetCategoryTree()
	var cl []*system.CategoryTree
	for _, c := range tree.Children {
		if !c.Show {
			continue
		}
		node := &system.CategoryTree{Category: c.Category, Children: []*system.CategoryTree{}}
		for _, sub := range c.Children {
			if sub.Show {
				node.Children = append(node.Children, &system.CategoryTree{Category: sub.Category, Children: []*system.CategoryTree{}})
			}
		}
		cl = append(cl, node)
	}
	return cl
}

func (i *IndexLogic) SearchFilmInfo(key string, page *system.Page) []system.MovieBasicInfo {
	ids := system.SearchFilmKeyword(key, page)
	return system.GetBasicInfoByIds(ids)
}

func (i *IndexLogic) GetFilmCategory(id int64, idType string, page *system.Page) []system.MovieBasicInfo {
	var basicList []system.MovieBasicInfo
	switch idType {
	case "pid":
		basicList = system.GetMovieListByPid(id, page)
	case "cid":
		basicList = system.GetMovieListByCid(id, page)
	}
	return basicList
}

func (i *IndexLogic) GetPidCategory(pid int64) *system.CategoryTree {
	tree := system.GetCategoryTree()
	for _, t := range tree.Children {
		if t.Id == pid {
			return t
		}
	}
	return nil
}

func (i *IndexLogic) RelateMovie(detail system.MovieDetailVo, page *system.Page) []system.MovieBasicInfo {
	search := system.SearchInfo{
		Mid:      detail.Mid,
		Cid:      detail.Cid,
		Name:     detail.Name,
		ClassTag: detail.ClassTag,
		Area:     detail.Area,
		Language: detail.Language,
	}
	return system.GetRelateMovieBasicInfo(search, page)
}

func (i *IndexLogic) SearchTags(pid int64) map[string]interface{} {
	return system.GetSearchTag(pid)
}

func multipleSource(detail *system.MovieDetail) []system.PlayLinkVo {
	var l []system.PlayLinkVo
	master := system.GetCollectSourceListByGrade(system.MasterCollect)
	if len(master) > 0 && len(detail.PlayList) > 0 {
		l = append(l, playbackGroups(master[0].Id, master[0].Name, detail.PlayFrom, detail.PlayList)...)
	} else if len(master) <= 0 && len(detail.PlayList) > 0 {
		l = append(l, playbackGroups("default", "Tuyến mặc định", detail.PlayFrom, detail.PlayList)...)
	}
	idMap := make(map[string]int)
	idMap[system.GenerateHashKey(detail.Name)] = 0
	if len(detail.SubTitle) > 0 {
		for _, s := range strings.Split(util.FormatSpecialChar(detail.SubTitle), ",") {
			if len(s) <= 0 {
				continue
			}
			idMap[system.GenerateHashKey(s)] = 0
		}
	}
	var ids []string
	for id := range idMap {
		ids = append(ids, id)
	}
	sMap := make(map[string]system.FilmSource)
	for _, c := range system.GetCollectSourceListByGrade(system.SlaveCollect) {
		sMap[c.Id] = c
	}
	for _, s := range system.GetMultiplePlay(ids, detail.DbId) {
		if len(s.PlayList) <= 0 {
			continue
		}
		source, exists := sMap[s.Sid]
		if !exists {
			continue
		}
		l = append(l, playbackGroups(s.Sid, source.Name, s.PlayFrom, s.PlayList)...)
	}
	return l
}

func playbackGroups(id, name string, from system.FromList, groups system.MoviePlayList) []system.PlayLinkVo {
	var result []system.PlayLinkVo
	for idx, items := range groups {
		if len(items) == 0 {
			continue
		}
		groupID, groupName, playFrom := id, name, ""
		if idx < len(from) {
			playFrom = from[idx]
		}
		if idx > 0 {
			groupID = fmt.Sprintf("%s:%d", id, idx)
			groupName = fmt.Sprintf("%s / %s", name, playFrom)
		}
		result = append(result, system.PlayLinkVo{Id: groupID, Name: groupName, PlayFrom: playFrom, LinkList: items})
	}
	return result
}

func (i *IndexLogic) loadFilmsByTags(st system.SearchTagsVO, page *system.Page) []system.MovieBasicInfo {
	ids := system.GetSearchInfosByTags(st, page)
	return system.GetBasicInfoByIds(ids)
}

func (i *IndexLogic) loadFilmClassify(pid int64, page *system.Page) map[string]interface{} {
	res := make(map[string]interface{})
	res["news"] = system.GetMovieListBySort(0, pid, page)
	res["top"] = system.GetMovieListBySort(1, pid, page)
	res["recent"] = system.GetMovieListBySort(2, pid, page)

	return res

}
