package system

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"log"
	"regexp"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/common/vi"
	"server/plugin/db"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Movie struct {
	Id       int64  `json:"id,string"`
	Name     string `json:"name"`
	Cid      int64  `json:"cid"`
	CName    string `json:"CName"`
	EnName   string `json:"enName"`
	Time     string `json:"time"`
	Remarks  string `json:"remarks"`
	PlayFrom string `json:"playFrom"`
}

type MovieBasicInfo struct {
	Id       int64   `json:"id,string"`
	Cid      int64   `json:"cid"`
	Pid      int64   `json:"pid"`
	Name     string  `json:"name"`
	SubTitle string  `json:"subTitle"`
	CName    string  `json:"cName"`
	State    string  `json:"state"`
	Picture  string  `json:"picture"`
	Actor    string  `json:"actor"`
	Director string  `json:"director"`
	Blurb    string  `json:"blurb"`
	Remarks  string  `json:"remarks"`
	Area     string  `json:"area"`
	Year     string  `json:"year"`
	Score    float64 `json:"score"`
	Hits     int64   `json:"hits"`
}

type PlayItem struct {
	Episode string `json:"episode"`
	Link    string `json:"link"`
}

type MoviePlayList [][]PlayItem

type FromList []string

type MovieDetail struct {
	Id           int64         `json:"id,string" gorm:"primaryKey;index:idx_detail_dedup,priority:2"`
	Mid          int64         `json:"mid,string" gorm:"uniqueIndex:idx_detail_mid"`
	Cid          int64         `json:"cid" gorm:"index:idx_detail_cid"`
	Pid          int64         `json:"pid" gorm:"index:idx_detail_pid"`
	Name         string        `json:"name" gorm:"type:text"`
	Picture      string        `json:"picture" gorm:"type:text"`
	SubTitle     string        `json:"subTitle"`
	CName        string        `json:"cName"`
	EnName       string        `json:"enName"`
	Initial      string        `json:"initial"`
	ClassTag     string        `json:"classTag"`
	Actor        string        `json:"actor" gorm:"type:text"`
	Director     string        `json:"director"`
	Writer       string        `json:"writer"`
	Blurb        string        `json:"blurb" gorm:"type:text"`
	Remarks      string        `json:"remarks"`
	ReleaseDate  string        `json:"releaseDate"`
	Area         string        `json:"area"`
	Language     string        `json:"language"`
	Year         string        `json:"year"`
	State        string        `json:"state"`
	UpdateTime   string        `json:"updateTime"`
	AddTime      int64         `json:"addTime"`
	DbId         int64         `json:"dbId" gorm:"index:idx_detail_dbid"`
	DbScore      string        `json:"dbScore"`
	Hits         int64         `json:"hits"`
	Content      string        `json:"content" gorm:"type:text"`
	PlayFrom     FromList      `json:"playFrom" gorm:"type:text"`
	DownFrom     string        `json:"DownFrom"`
	PlayList     MoviePlayList `json:"playList" gorm:"type:text"`
	DownloadList MoviePlayList `json:"downloadList" gorm:"type:text"`
	SourceID     string        `json:"sourceId" gorm:"size:191;not null;default:'';index:idx_detail_source"`
	Revision     int64         `json:"revision" gorm:"not null;default:0"`
}

type SlaveMovieInfo struct {
	Id       int64         `json:"id" gorm:"primaryKey"`
	Sid      string        `json:"sid" gorm:"index:idx_slave_sid"`
	Mid      string        `json:"mid" gorm:"index:idx_slave_mid"`
	DbId     int64         `json:"dbId" gorm:"index:idx_slave_dbid"`
	PlayList MoviePlayList `json:"playList" gorm:"type:text"`
	PlayFrom FromList      `json:"playFrom" gorm:"type:text"`
}

func (m *MovieDetail) TableName() string {
	return config.MovieDetailName
}

func (m *SlaveMovieInfo) TableName() string {
	return config.SlaveMovieInfo
}

func CreateMovieDetailTable() {
	if err := InitFilmManage(db.Mdb); err != nil {
		log.Println("Initialize MovieDetails Failed: ", err)
	}
}

func ExistMovieDetailTable() bool {
	return db.Mdb.Migrator().HasTable(&MovieDetail{})
}

func ResetMovieDetailTable() {
	var m MovieDetail
	if err := db.TruncateTable(m.TableName()); err != nil {
		log.Println("MovieDetailTable Reset Error: ", err)
	}
}

func CreateSlaveMovieInfoTable() {
	if !ExistSlaveMovieInfoTable() {
		if err := db.Mdb.AutoMigrate(&SlaveMovieInfo{}); err != nil {
			log.Println("Create Table SlaveMovieInfoTable Failed: ", err)
		}
	} else if !db.Mdb.Migrator().HasColumn(&SlaveMovieInfo{}, "PlayFrom") {
		if err := db.Mdb.Migrator().AddColumn(&SlaveMovieInfo{}, "PlayFrom"); err != nil {
			log.Println("Add SlaveMovieInfo PlayFrom Failed: ", err)
		}
	}
}

func ExistSlaveMovieInfoTable() bool {
	return db.Mdb.Migrator().HasTable(&SlaveMovieInfo{})
}

func ResetSlaveMovieInfoTable() {
	var s SlaveMovieInfo
	if err := db.TruncateTable(s.TableName()); err != nil {
		log.Println("SlaveMovieInfoTable Reset Error: ", err)
	}
}

func DelSlaveMovieInfos(id string) {
	// Xóa quá nhiều dữ liệu cùng lúc sẽ gây khóa bảng (lock table), vì vậy không xử lý tại đây.
}

func AddMovieDetailIndex() {
	if err := db.Mdb.AutoMigrate(&MovieDetail{}); err != nil {
		log.Println("Add MovieDetail Index Failed: ", err)
	}
}

func AddSlaveMovieInfoIndex() {
	if err := db.Mdb.AutoMigrate(&SlaveMovieInfo{}); err != nil {
		log.Println("Add SlaveMovieInfo Index Failed: ", err)
	}
}

func (m *MoviePlayList) Scan(value interface{}) error {
	b, ok := toBytes(value)
	if !ok {
		*m = nil
		return nil
	}
	return json.Unmarshal(b, m)
}

func (m MoviePlayList) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

func (fl *FromList) Scan(value interface{}) error {
	b, ok := toBytes(value)
	if !ok {
		*fl = nil
		return nil
	}
	return json.Unmarshal(b, fl)
}

func (fl FromList) Value() (driver.Value, error) {
	if fl == nil {
		return nil, nil
	}
	return json.Marshal(fl)
}

func toBytes(value interface{}) ([]byte, bool) {
	switch v := value.(type) {
	case nil:
		return nil, false
	case []byte:
		return v, true
	case string:
		return []byte(v), true
	default:
		return nil, false
	}
}

func SaveDetails(ml []MovieDetail) error {
	return UpsertMovieDetails(ml)
}

func normalizeDetailFiniteFields(ml []MovieDetail) {
	for i := range ml {
		if norm, ok := vi.NormalizeArea(ml[i].Area); ok {
			ml[i].Area = norm
		}
		if norm, ok := vi.NormalizeLanguage(ml[i].Language); ok {
			ml[i].Language = norm
		}
		if ml[i].ClassTag != "" {
			ml[i].ClassTag = vi.NormalizeClassTags(ml[i].ClassTag)
		}
		if ml[i].Remarks != "" {
			ml[i].Remarks = vi.NormalizeRemarks(ml[i].Remarks)
		}
	}
}

func UpsertMovieDetails(ml []MovieDetail) error {
	normalizeDetailFiniteFields(ml)
	err := collectFilmDetails(db.Mdb, ml)
	if err == nil && len(ml) > 0 {
		ClearPublicCache()
	}
	return err
}

func SaveDetail(m MovieDetail) error {
	return UpsertMovieDetails([]MovieDetail{m})
}

func BatchUpdateDetails(ml []MovieDetail) error {
	return UpsertMovieDetails(ml)
}

func ExistMovieDetailByMid(mid int64) bool {
	var count int64
	db.Mdb.Model(&MovieDetail{}).Where("mid = ?", mid).Count(&count)
	return count > 0
}

func SaveSitePlayList(sl []SlaveMovieInfo) (err error) {
	if len(sl) <= 0 {
		return nil
	}
	if err = db.Mdb.CreateInBatches(&sl, 200).Error; err != nil {
		log.Println("Lưu thông tin phim của nguồn phụ thất bại: ", err)
	}
	return err
}

func UpdateSitePlayList(id string, ml []MovieDetail) (err error) {
	if len(ml) <= 0 {
		return nil
	}
	var sl []SlaveMovieInfo
	for _, m := range ml {
		s := SlaveMovieInfo{Sid: id, Mid: GenerateHashKey(m.Name), DbId: m.DbId, PlayList: m.PlayList, PlayFrom: m.PlayFrom}
		if sid := ExistSlaveMovieInfo(s); sid > 0 {
			if err = db.Mdb.Model(&SlaveMovieInfo{}).Where("id = ?", sid).Updates(map[string]interface{}{
				"play_list": s.PlayList, "play_from": s.PlayFrom, "mid": s.Mid}).Error; err != nil {
				log.Println("Cập nhật thông tin phim của nguồn phụ thất bại: ", err)
			}
			continue
		}
		sl = append(sl, s)
	}
	if len(sl) > 0 {
		if err = db.Mdb.CreateInBatches(&sl, 200).Error; err != nil {
			log.Println("Lưu thông tin phim của nguồn phụ thất bại: ", err)
		}
	}
	return
}

func BatchUpdateSlaveInfo(sl []SlaveMovieInfo) (err error) {
	if len(sl) <= 0 {
		return nil
	}
	var insert []SlaveMovieInfo
	for _, s := range sl {
		if id := ExistSlaveMovieInfo(s); id > 0 {
			if err = db.Mdb.Model(&SlaveMovieInfo{}).Where("id = ?", id).Updates(map[string]interface{}{
				"play_list": s.PlayList, "play_from": s.PlayFrom}).Error; err != nil {
				log.Println("Cập nhật thông tin phim của nguồn phụ thất bại: ", err)
			}
			continue
		}
		insert = append(insert, s)
	}
	if len(insert) > 0 {
		if err = db.Mdb.CreateInBatches(&insert, 200).Error; err != nil {
			log.Println("Lưu thông tin phim của nguồn phụ thất bại: ", err)
		}
	}
	return err
}

func DelSlaveInfoBySid(id string) {
	var count int64
	db.Mdb.Model(&SlaveMovieInfo{}).Where("sid = ?", id).Count(&count)
	if count <= 0 {
		return
	}
	for {
		res := db.Mdb.Where("sid = ?", id).Limit(5000).Delete(&SlaveMovieInfo{})
		if res.Error != nil {
			log.Println("Delete SlaveMovieInfo Failed: ", res.Error)
			break
		}
		if res.RowsAffected == 0 {
			log.Println("Delete SlaveMovieInfo Over !!!")
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func ExistSlaveMovieInfo(s SlaveMovieInfo) int64 {
	var id int64
	query := db.Mdb.Model(&SlaveMovieInfo{}).Select("id").Where("sid = ?", s.Sid)
	if s.DbId > 0 {
		query = query.Where("mid = ? OR db_id = ?", s.Mid, s.DbId)
	} else {
		query = query.Where("mid = ?", s.Mid)
	}
	if err := query.First(&id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0
		}
		log.Println("Find SlaveMovieInfo Failed: ", err)
		return 0
	}
	return id
}

func SyncMovieDetail(sid string, grade SourceGrade, mode int) {
	log.Printf("SyncMovieDetail: collect data is written directly to database, skip [%s]\n", sid)
}

func GetDetailByMid(mid int64) MovieDetail {
	var m MovieDetail
	if err := db.Mdb.Where("mid = ?", mid).Limit(1).Find(&m).Error; err != nil {
		log.Println("Find MovieDetail Failed: ", err)
		return m
	}
	ReplaceDetailPic(&m)
	return m
}

func GetBasicInfoByMid(mid int64) MovieBasicInfo {
	var basic MovieBasicInfo
	var d MovieDetail
	if err := db.Mdb.Model(&MovieDetail{}).Select("id, mid, cid, pid, name, sub_title, c_name, state, picture, actor, director,"+
		" content, remarks, area, year, db_score, hits").Where("mid = ?", mid).First(&d).Error; err != nil {
		log.Println("Find MovieDetail Failed: ", err)
		return basic
	}
	ReplaceDetailPic(&d)
	basic = ConvertBasicInfo(d)
	return basic
}

func GetBasicInfoByIds(ids []int64) []MovieBasicInfo {
	return BasicInfoMap(ids).Ordered(ids)
}

type BasicFilms map[int64]MovieBasicInfo

func BasicInfoMap(ids []int64) BasicFilms {
	if len(ids) == 0 {
		return nil
	}
	var ml []MovieDetail
	if err := db.Mdb.Model(&MovieDetail{}).Select("id, mid, cid, pid, name, sub_title, c_name, state, picture, actor, director,"+
		" content, remarks, area, year, db_score, hits").Where("mid IN ?", ids).Find(&ml).Error; err != nil {
		log.Println("BatchFind BasicInfo Failed: ", err)
		return nil
	}
	bMap := make(BasicFilms, len(ml))
	replaceListPictures(ml)
	for _, m := range ml {
		bMap[m.Mid] = ConvertBasicInfo(m)
	}
	return bMap
}

func (bMap BasicFilms) Ordered(ids []int64) []MovieBasicInfo {
	var l []MovieBasicInfo
	for _, id := range ids {
		if b, ok := bMap[id]; ok {
			l = append(l, b)
		}
	}
	return l
}

func GetMovieListByPid(pid int64, page *Page) []MovieBasicInfo {
	var count int64
	db.Mdb.Model(&SearchInfo{}).Where("pid = ?", pid).Count(&count)
	page.Total = int(count)
	page.PageCount = int((page.Total + page.PageSize - 1) / page.PageSize)
	var ids []int64
	if err := db.Mdb.Model(&SearchInfo{}).Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).
		Select("mid").Where("pid = ?", pid).Order("update_stamp DESC").Find(&ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	return GetBasicInfoByIds(ids)
}

func GetMovieListByCid(cid int64, page *Page) []MovieBasicInfo {
	var count int64
	db.Mdb.Model(&SearchInfo{}).Where("cid = ?", cid).Count(&count)
	page.Total = int(count)
	page.PageCount = int((page.Total + page.PageSize - 1) / page.PageSize)
	var ids []int64
	if err := db.Mdb.Model(&SearchInfo{}).Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).
		Select("mid").Where("cid = ?", cid).Order("update_stamp DESC").Find(&ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	return GetBasicInfoByIds(ids)
}

func GetRelateMovieBasicInfo(search SearchInfo, page *Page) []MovieBasicInfo {
	if page.Current <= 0 {
		page.Current = 1
	}
	if page.PageSize <= 0 {
		page.PageSize = 14
	}
	name := util.CleanFilmName(search.Name)
	if len(name) <= 0 {
		name = search.Name
	}
	kw := likeKeyword(name)
	conds := []string{"name LIKE ?", "sub_title LIKE ?"}
	args := []interface{}{kw, kw}
	tags := strings.ReplaceAll(util.FormatSpecialChar(strings.ReplaceAll(search.ClassTag, " ", "")), ",", ",")
	for _, t := range strings.Split(tags, ",") {
		if len(t) <= 0 {
			continue
		}
		conds = append(conds, "class_tag LIKE ?")
		args = append(args, likeKeyword(t))
	}
	qw := db.Mdb.Model(&SearchInfo{}).Select("mid").Where("cid = ?", search.Cid).
		Where("("+strings.Join(conds, " OR ")+")", args...).
		Where("mid <> ?", search.Mid)
	var ids []int64
	if err := qw.Order("hits DESC, update_stamp DESC").Limit(page.PageSize).
		Offset((page.Current - 1) * page.PageSize).Find(&ids).Error; err != nil {
		log.Println("Find RelateMovie Failed: ", err)
		return nil
	}
	if len(ids) <= 0 {
		db.Mdb.Model(&SearchInfo{}).Select("mid").Where("cid = ? AND mid <> ?", search.Cid, search.Mid).
			Order("hits DESC").Limit(page.PageSize).Find(&ids)
	}
	return GetBasicInfoByIds(ids)
}

func GetMultiplePlay(mIds []string, dbId int64) []SlaveMovieInfo {
	var l []SlaveMovieInfo
	for _, c := range GetCollectSourceListByGrade(SlaveCollect) {
		if !c.State {
			continue
		}
		var s SlaveMovieInfo
		if dbId > 0 {
			if err := db.Mdb.Select("id, sid, mid, play_list, play_from").Where("sid = ? AND db_id = ?", c.Id, dbId).
				Limit(1).Find(&s).Error; err == nil && s.Id > 0 {
				l = append(l, s)
				continue
			}
		}
		if len(mIds) > 0 {
			if err := db.Mdb.Select("id, sid, mid, play_list, play_from").Where("sid = ? AND mid IN ?", c.Id, mIds).
				Limit(1).Find(&s).Error; err == nil && s.Id > 0 {
				l = append(l, s)
			}
		}
	}
	return l
}

const (
	FilmHitsUpdated   = "updated"
	FilmHitsSimilar   = "similar"
	FilmHitsAmbiguous = "ambiguous"
	FilmHitsMissing   = "missing"
)

type FilmHitsResult struct {
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Count   int      `json:"count"`
	Hits    int64    `json:"hits"`
	Matches []string `json:"matches,omitempty"`
}

func BatchUpdateFilmHits(names []string, hits int64, add, refresh bool, now int64) ([]FilmHitsResult, error) {
	results := make([]FilmHitsResult, 0, len(names))
	err := db.Mdb.Transaction(func(tx *gorm.DB) error {
		for _, name := range names {
			var films []MovieDetail
			if err := tx.Select("id, mid, name, hits").Where("name = ?", name).Find(&films).Error; err != nil {
				return err
			}
			status := FilmHitsUpdated
			if len(films) == 0 {
				if err := tx.Select("id, mid, name, hits").Where("name LIKE ?", likeKeyword(name)).Limit(6).Find(&films).Error; err != nil {
					return err
				}
				status = FilmHitsSimilar
			}
			if len(films) == 0 {
				results = append(results, FilmHitsResult{Name: name, Status: FilmHitsMissing})
				continue
			}
			if status == FilmHitsSimilar && len(films) > 1 {
				candidates := make([]string, 0, len(films))
				for _, f := range films {
					candidates = append(candidates, f.Name)
				}
				results = append(results, FilmHitsResult{Name: name, Status: FilmHitsAmbiguous, Matches: candidates})
				continue
			}
			result := FilmHitsResult{Name: name, Status: status, Count: len(films)}
			for _, film := range films {
				value := hits
				if add {
					value += film.Hits
				}
				if err := tx.Model(&MovieDetail{}).Where("id = ?", film.Id).Update("hits", value).Error; err != nil {
					return err
				}
				search := map[string]any{"hits": value}
				if refresh {
					search["update_stamp"] = now
				}
				if err := tx.Model(&SearchInfo{}).Where("mid = ?", film.Mid).Updates(search).Error; err != nil {
					return err
				}
				result.Hits = value
				if status == FilmHitsSimilar {
					result.Matches = append(result.Matches, film.Name)
				}
			}
			results = append(results, result)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

var releaseYearPattern = regexp.MustCompile(`[1-9][0-9]{3}`)

func ConvertSearchInfo(m MovieDetail) SearchInfo {
	score, _ := strconv.ParseFloat(m.DbScore, 64)
	stamp, _ := time.ParseInLocation(time.DateTime, m.UpdateTime, time.Local)
	year, err := strconv.ParseInt(releaseYearPattern.FindString(m.ReleaseDate), 10, 64)
	if err != nil {
		year = 0
	}
	return SearchInfo{
		Mid:          m.Mid,
		Cid:          m.Cid,
		Pid:          m.Pid,
		Name:         m.Name,
		SubTitle:     m.SubTitle,
		CName:        m.CName,
		ClassTag:     m.ClassTag,
		Area:         m.Area,
		Language:     m.Language,
		Year:         year,
		Initial:      m.Initial,
		Score:        score,
		Hits:         m.Hits,
		UpdateStamp:  stamp.Unix(),
		State:        m.State,
		Remarks:      m.Remarks,
		ReleaseStamp: m.AddTime,
	}
}

func ConvertBasicInfo(m MovieDetail) MovieBasicInfo {
	score, _ := strconv.ParseFloat(m.DbScore, 64)
	return MovieBasicInfo{Id: m.Mid, Cid: m.Cid, Pid: m.Pid, Name: m.Name, SubTitle: m.SubTitle,
		CName: m.CName, State: m.State, Picture: m.Picture, Actor: m.Actor, Director: m.Director, Blurb: m.Content,
		Remarks: m.Remarks, Area: m.Area, Year: m.Year, Score: score, Hits: m.Hits}
}

var (
	reHashSpaces    = regexp.MustCompile(`\s+`)
	reHashEdgePunct = regexp.MustCompile(`^[[:punct:]]+|[[:punct:]]+$`)
)

func GenerateHashKey[K string | ~int | int64](key K) string {
	mName := vi.FoldVietnamese(fmt.Sprint(key))
	mName = reHashSpaces.ReplaceAllString(mName, "")
	rules := []string{
		"season", "s", "phan", "s", "mua", "s", "第", "s", "季", "", "期", "", "画", "",
		"剧场版", "ovo", "映画", "ovo", "电影版", "ovo", "bandienanh", "ovo", "banchieurap", "ovo",
		"themovie", "ovo", "movie", "ovo", "(movie)", "ovo", "〔映画〕", "ovo",
		"Ⅰ", "1", "Ⅱ", "2", "Ⅲ", "3",
		"∫", "1", "∬", "2", "∮", "3", "Ⅳ", "4", "Ⅴ", "5", "Ⅵ", "6", "Ⅶ", "7", "Ⅷ", "8", "Ⅸ", "9", "Ⅹ", "10",
		"一", "1", "二", "2", "三", "3", "四", "4", "五", "5", "六", "6", "七", "7", "八", "8", "九", "9",
		"★", "", "☆", "", "◆", "", "◇", "", "●", "", "○", "",
		"【", "", "】", "", "〖", "", "〗", "", "〔", "", "〕", "",
		"「", "", "」", "", "『", "", "』", "",
		"|", "", "｜", "",
		"~", "", "～", "",
		"...", "", "……", "",
		"!", "", "！", "", "?", "", "？", "",
		"(", "", ")", "", "（", "", "）", "",
		"[", "", "]", "", "［", "", "］", "",
		"{", "", "}", "", "｛", "", "｝", "",
		"＆", "&", "＋", "+",
		"-", "", "－", "", "—", "", "–", "",
		"_", "", "＿", "",
		".", "", "．", "", "。", "",
		",", "", "，", "",
		":", "", "：", "",
		";", "", "；", "",
		"'", "", "’", "", "\"", "", "“", "", "”", "",
		"`", "", "｀", "",
	}
	mName = strings.NewReplacer(rules...).Replace(mName)
	mName = reHashEdgePunct.ReplaceAllString(mName, "")
	h := fnv.New32a()
	_, err := h.Write([]byte(mName))
	if err != nil {
		return ""
	}
	return fmt.Sprint(h.Sum32())
}
