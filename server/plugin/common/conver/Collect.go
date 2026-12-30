package conver

import (
	"encoding/xml"
	"log"
	"net/url"
	"server/config"
	"server/model/collect"
	"server/model/system"
	"server/plugin/common/util"
	"strings"
)


func GenCategoryTree(list []collect.FilmClass) *system.CategoryTree {
	tree := &system.CategoryTree{Category: &system.Category{Id: 0, Pid: -1, Name: "Danh mục", Show: true}}
	temp := make(map[int64]*system.CategoryTree)
	temp[tree.Id] = tree
	for _, c := range list {
		category, ok := temp[c.TypeID]
		if ok {
			category.Category = &system.Category{Id: c.TypeID, Pid: c.TypePid, Name: c.TypeName, Show: true}
		} else {
			category = &system.CategoryTree{Category: &system.Category{Id: c.TypeID, Pid: c.TypePid, Name: c.TypeName, Show: true}}
			temp[c.TypeID] = category
		}
		parent, ok := temp[category.Pid]
		if !ok {
			parent = &system.CategoryTree{Category: &system.Category{Id: c.TypePid}}
			temp[c.TypePid] = parent
		}
		parent.Children = append(parent.Children, category)
	}

	return tree
}

func ConvertCategoryList(tree system.CategoryTree) []system.Category {
	var cl = []system.Category{system.Category{Id: tree.Id, Pid: tree.Pid, Name: tree.Name, Show: tree.Show}}
	for _, c := range tree.Children {
		cl = append(cl, system.Category{Id: c.Id, Pid: c.Pid, Name: c.Name, Show: c.Show})
		if c.Children != nil && len(c.Children) > 0 {
			for _, subC := range c.Children {
				cl = append(cl, system.Category{Id: subC.Id, Pid: subC.Pid, Name: subC.Name, Show: subC.Show})
			}
		}
	}
	return cl
}

func ConvertFilmDetails(details []collect.FilmDetail) []system.MovieDetail {
	var dl []system.MovieDetail
	for _, d := range details {
		dl = append(dl, ConvertFilmDetail(d))
	}
	return dl

}

func ConvertFilmDetail(detail collect.FilmDetail) system.MovieDetail {

	md := system.MovieDetail{
		Mid:      detail.VodID,
		Cid:      detail.TypeID,
		Pid:      detail.TypeID1,
		Name:     detail.VodName,
		Picture:  detail.VodPic,
		DownFrom: detail.VodDownFrom,
		SubTitle: detail.VodSub,
		CName:    detail.TypeName,
		EnName:   detail.VodEn,
		Initial:  detail.VodLetter,
		ClassTag: detail.VodClass,
		Actor:    util.TruncateBySep(detail.VodActor, 3),
		Director: util.TruncateBySep(detail.VodDirector, 2),
		Writer:   util.TruncateBySep(detail.VodWriter, 2),
		Blurb:       "",
		Remarks:     detail.VodRemarks,
		ReleaseDate: detail.VodPubDate,
		Area:        detail.VodArea,
		Language:    detail.VodLang,
		Year:        detail.VodYear,
		State:       detail.VodState,
		UpdateTime:  detail.VodTime,
		AddTime:     detail.VodTimeAdd,
		DbId:        detail.VodDouBanID,
		DbScore:     detail.VodDouBanScore,
		Hits:        detail.VodHits,
		Content:     detail.VodContent,
	}
	sep := detail.VodPlayNote
	if sep == "" {
		sep = "$$$"
	}
	from := strings.Split(detail.VodPlayFrom, sep)
	for idx, group := range strings.Split(detail.VodPlayURL, sep) {
		name := ""
		if idx < len(from) {
			name = from[idx]
		}
		var items []system.PlayItem
		for _, item := range ConvertPlayUrl(group) {
			u, err := url.Parse(item.Link)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				continue
			}
			if name == "jlplayer" || name == "jlm3u8" || strings.Contains(u.Path, ".m3u8") || strings.Contains(u.Path, ".mp4") {
				items = append(items, item)
			}
		}
		if len(items) > 0 {
			md.PlayFrom = append(md.PlayFrom, name)
			md.PlayList = append(md.PlayList, items)
		}
	}

	return md
}

func GenFilmPlayList(playUrl, separator string) system.MoviePlayList {
	var res system.MoviePlayList
	if separator != "" {
		for _, l := range strings.Split(playUrl, separator) {
			if strings.Contains(l, ".m3u8") || strings.Contains(l, ".mp4") {
				res = append(res, ConvertPlayUrl(l))
			}
		}
	} else {
		if strings.Contains(playUrl, ".m3u8") || strings.Contains(playUrl, ".mp4") {
			res = append(res, ConvertPlayUrl(playUrl))
		}
	}
	return res
}

func GenAllFilmPlayList(playUrl, separator string) system.MoviePlayList {
	var res system.MoviePlayList
	if separator != "" {
		for _, l := range strings.Split(playUrl, separator) {
			res = append(res, ConvertPlayUrl(l))
		}
		return res
	}
	res = append(res, ConvertPlayUrl(playUrl))
	return res
}

func ConvertPlayUrl(playUrl string) []system.PlayItem {
	var l []system.PlayItem
	for _, p := range strings.Split(playUrl, "#") {
		if strings.Contains(p, "$") {
			parts := strings.SplitN(p, "$", 2)
			l = append(l, system.PlayItem{
				Episode: parts[0],
				Link:    parts[1],
			})
		} else {
			l = append(l, system.PlayItem{
				Episode: "(｀・ω・´)",
				Link:    p,
			})
		}
	}
	return l
}

func ConvertVirtualPicture(details []system.MovieDetail) []system.VirtualPicture {
	var l []system.VirtualPicture
	for _, d := range details {
		if len(d.Picture) > 0 {
			l = append(l, system.VirtualPicture{Id: d.Id, Link: d.Picture})
		}
	}
	return l
}


func DetailCovertList(details []collect.FilmDetail) []collect.FilmList {
	var l []collect.FilmList
	for _, d := range details {
		fl := collect.FilmList{
			VodID:       d.VodID,
			VodName:     d.VodName,
			TypeID:      d.TypeID,
			TypeName:    d.TypeName,
			VodEn:       d.VodEn,
			VodTime:     d.VodTime,
			VodRemarks:  d.VodRemarks,
			VodPlayFrom: d.VodPlayFrom,
		}
		l = append(l, fl)
	}
	return l
}

func DetailCovertXml(details []collect.FilmDetail) []collect.VideoDetail {
	var vl []collect.VideoDetail
	for _, d := range details {
		vl = append(vl, collect.VideoDetail{
			Last:     d.VodTime,
			ID:       d.VodID,
			Tid:      d.TypeID,
			Name:     collect.CDATA{Text: d.VodName},
			Type:     d.TypeName,
			Pic:      d.VodPic,
			Lang:     d.VodLang,
			Area:     d.VodArea,
			Year:     d.VodYear,
			State:    d.VodState,
			Note:     collect.CDATA{Text: d.VodRemarks},
			Actor:    collect.CDATA{Text: d.VodActor},
			Director: collect.CDATA{Text: d.VodDirector},
			DL:       collect.DL{DD: []collect.DD{collect.DD{Flag: d.VodPlayFrom, Value: d.VodPlayURL}}},
			Des:      collect.CDATA{Text: d.VodContent},
		})
	}
	return vl
}

func DetailCovertListXml(details []collect.FilmDetail) []collect.VideoList {
	var vl []collect.VideoList
	for _, d := range details {
		vl = append(vl, collect.VideoList{
			Last: d.VodTime,
			ID:   d.VodID,
			Tid:  d.TypeID,
			Name: collect.CDATA{Text: d.VodName},
			Type: d.TypeName,
			Dt:   d.VodPlayFrom,
			Note: collect.CDATA{Text: d.VodRemarks},
		})
	}
	s, _ := xml.Marshal(vl[0])
	log.Println(string(s))
	return vl
}

func ClassListCovertXml(cl []collect.FilmClass) collect.ClassXL {
	var l collect.ClassXL
	for _, c := range cl {
		l.ClassX = append(l.ClassX, collect.ClassX{ID: c.TypeID, Value: c.TypeName})
	}
	return l
}

func FilterFilmDetail(fd collect.FilmDetail, t int64) collect.FilmDetail {
	if strings.Contains(fd.VodPlayURL, fd.VodPlayNote) {
		switch t {
		case 2:
			fd.VodPlayFrom = config.PlayFormAll
		case 1, 0:
			for _, v := range strings.Split(fd.VodPlayURL, fd.VodPlayNote) {
				if t == 0 && (strings.Contains(v, ".m3u8") || strings.Contains(v, ".mp4")) {
					fd.VodPlayFrom = config.PlayForm
					fd.VodPlayURL = v
				} else if t == 1 && !strings.Contains(v, ".m3u8") && !strings.Contains(v, ".mp4") {
					fd.VodPlayFrom = config.PlayFormCloud
					fd.VodPlayURL = v
				}
			}

		}
	} else {
		fd.VodPlayFrom = config.PlayForm
	}

	return fd
}
