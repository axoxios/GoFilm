package system

import (
	"encoding/json"
	"errors"
	"log"
	"server/config"
	"server/plugin/common/util"
	"sort"
)


type SourceGrade int

const (
	MasterCollect SourceGrade = iota
	SlaveCollect
)

type CollectResultModel int

const (
	JsonResult CollectResultModel = iota
	XmlResult
)

type ResourceType int

func (rt ResourceType) GetActionType() string {
	var ac string = ""
	switch rt {
	case CollectVideo:
		ac = "detail"
	case CollectArticle:
		ac = "article"
	case CollectActor:
		ac = "actor"
	case CollectRole:
		ac = "role"
	case CollectWebSite:
		ac = "web"
	default:
		ac = "detail"
	}
	return ac
}

const (
	CollectVideo = iota
	CollectArticle
	CollectActor
	CollectRole
	CollectWebSite
)

type FilmSource struct {
	Id           string             `json:"id"`
	Name         string             `json:"name"`
	Uri          string             `json:"uri"`
	ResultModel  CollectResultModel `json:"resultModel"`
	Grade        SourceGrade        `json:"grade"`
	SyncPictures bool               `json:"syncPictures"`
	CollectType  ResourceType       `json:"collectType"`
	State        bool               `json:"state"`
	Interval     int                `json:"interval"`
}

func SaveCollectSourceList(list []FilmSource) error {
	sort.SliceStable(list, func(i, j int) bool { return list[i].Grade < list[j].Grade })
	data, _ := json.Marshal(list)
	return KVSet(config.FilmSourceListKey, string(data), config.ManageConfigExpired)
}

func GetCollectSourceList() []FilmSource {
	var l []FilmSource
	if data := KVGet(config.FilmSourceListKey); len(data) > 0 {
		if err := json.Unmarshal([]byte(data), &l); err != nil {
			log.Println("Get CollectSourceList Error: ", err)
			return nil
		}
	}
	return l
}

func GetCollectSourceListByGrade(grade SourceGrade) []FilmSource {
	var l []FilmSource
	for _, s := range GetCollectSourceList() {
		if s.Grade == grade {
			l = append(l, s)
		}
	}
	return l
}

func FindCollectSourceById(id string) *FilmSource {
	for _, v := range GetCollectSourceList() {
		if v.Id == id {
			fs := v
			return &fs
		}
	}
	return nil
}

func DelCollectResource(id string) {
	var l []FilmSource
	changed := false
	for _, v := range GetCollectSourceList() {
		if v.Id == id {
			changed = true
			continue
		}
		l = append(l, v)
	}
	if changed {
		if err := SaveCollectSourceList(l); err != nil {
			log.Println("Delete CollectSource Failed: ", err)
		}
	}
}

func AddCollectSource(s FilmSource) error {
	l := GetCollectSourceList()
	for _, v := range l {
		if v.Uri == s.Uri {
			return errors.New("Nguồn thu thập này đã tồn tại, vui lòng không thêm trùng")
		}
	}
	s.Id = util.GenerateSalt()
	l = append(l, s)
	return SaveCollectSourceList(l)
}

func UpdateCollectSource(s FilmSource) error {
	l := GetCollectSourceList()
	for _, v := range l {
		if v.Id != s.Id && v.Uri == s.Uri {
			return errors.New("Liên kết nguồn thu thập này đã có ở một nguồn khác, vui lòng không thêm trùng")
		}
	}
	for i, v := range l {
		if v.Id == s.Id {
			l[i] = s
			return SaveCollectSourceList(l)
		}
	}
	return errors.New("Thông tin nguồn thu thập không tồn tại")
}

func ClearAllCollectSource() {
	KVDel(config.FilmSourceListKey)
}

func ExistCollectSourceList() bool {
	return len(GetCollectSourceList()) > 0
}
