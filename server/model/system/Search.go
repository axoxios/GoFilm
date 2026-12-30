package system

import (
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"server/config"
	"server/plugin/common/param"
	"server/plugin/db"
	"strconv"
	"server/plugin/common/vi"
	"strings"
	"time"

	"gorm.io/gorm"
)

type SearchInfo struct {
	gorm.Model
	Mid          int64   `json:"mid,string" gorm:"index:idx_search_mid"`
	Cid          int64   `json:"cid" gorm:"index:idx_search_cid;index:idx_search_cid_time,priority:1"`
	Pid          int64   `json:"pid" gorm:"index:idx_search_pid;index:idx_search_pid_time,priority:1"`
	Name         string  `json:"name"`
	SubTitle     string  `json:"subTitle"`
	CName        string  `json:"cName"`
	ClassTag     string  `json:"classTag"`
	Area         string  `json:"area"`
	Language     string  `json:"language"`
	Year         int64   `json:"year" gorm:"index:idx_search_year"`
	Initial      string  `json:"initial"`
	Score        float64 `json:"score" gorm:"index:idx_search_score"`
	UpdateStamp  int64   `json:"updateStamp" gorm:"index:idx_search_time;index:idx_search_pid_time,priority:2;index:idx_search_cid_time,priority:2"`
	Hits         int64   `json:"hits" gorm:"index:idx_search_hits"`
	State        string  `json:"state"`
	Remarks      string  `json:"remarks"`
	ReleaseStamp int64   `json:"releaseStamp" gorm:"index:idx_search_release"`
}

type Tag struct {
	Name  string      `json:"name"`
	Value interface{} `json:"value"`
}


func (s *SearchInfo) TableName() string {
	return config.SearchTableName
}

func CreateSearchTable() {
	if !ExistSearchTable() {
		err := db.Mdb.AutoMigrate(&SearchInfo{})
		if err != nil {
			log.Println("Create Table SearchInfo Failed: ", err)
		}
		return
	}
	migrator := db.Mdb.Migrator()
	for _, name := range []string{"idx_search_pid_time", "idx_search_cid_time"} {
		if !migrator.HasIndex(&SearchInfo{}, name) {
			if err := migrator.CreateIndex(&SearchInfo{}, name); err != nil {
				log.Println("Tạo chỉ mục thời gian danh mục thất bại", err)
			}
		}
	}
}

func ExistSearchTable() bool {
	return db.Mdb.Migrator().HasTable(&SearchInfo{})
}

func AddSearchIndex() {
	if err := db.Mdb.AutoMigrate(&SearchInfo{}); err != nil {
		log.Println("Add Search Index Failed: ", err)
	}
}

func FilmZero() {
	ResetSearchTable()
	ResetMovieDetailTable()
}

func ResetSearchTable() {
	var s SearchInfo
	if err := db.Mdb.Migrator().DropTable(&SearchInfo{}); err != nil {
		log.Println("Drop Table SearchInfo Failed: ", err)
	}
	if err := db.Mdb.AutoMigrate(&SearchInfo{}); err != nil {
		log.Println("Create Table SearchInfo Failed: ", err)
	}
	_ = s
}

func TunCateSearchTable() {
	var s SearchInfo
	if err := db.TruncateTable(s.TableName()); err != nil {
		log.Println("TRUNCATE TABLE Error: ", err)
	}
}


func SaveSearchInfo(s SearchInfo) error {
	if !ExistSearchInfo(s.Mid) {
		if err := db.Mdb.Create(&s).Error; err != nil {
			return err
		}
		BatchHandleSearchTag(s)
		return nil
	}
	return db.Mdb.Model(&SearchInfo{}).Where("mid = ?", s.Mid).Updates(SearchInfo{
		UpdateStamp: s.UpdateStamp, Hits: s.Hits, State: s.State,
		Remarks: s.Remarks, Score: s.Score, ReleaseStamp: s.ReleaseStamp}).Error
}

func BatchSaveOrUpdate(ml []MovieDetail) error {
	var sl []SearchInfo
	for _, m := range ml {
		s := ConvertSearchInfo(m)
		if ExistSearchInfo(s.Mid) {
			err := db.Mdb.Model(&SearchInfo{}).Where("mid = ?", s.Mid).Updates(SearchInfo{
				UpdateStamp: s.UpdateStamp, Hits: s.Hits, State: s.State,
				Remarks: s.Remarks, Score: s.Score, ReleaseStamp: s.ReleaseStamp}).Error
			if err != nil {
				log.Println("Save Search Info error: ", err)
			}
			continue
		}
		BatchHandleSearchTag(s)
		sl = append(sl, s)
	}
	if len(sl) > 0 {
		if err := db.Mdb.Create(&sl).Error; err != nil {
			return err
		}
	}
	return nil
}

func BatchSaveSearchInfo(ml []MovieDetail) {
	var sl []SearchInfo
	for _, m := range ml {
		s := ConvertSearchInfo(m)
		sl = append(sl, s)
	}
	if len(sl) <= 0 {
		return
	}
	var mids []int64
	for _, s := range sl {
		mids = append(mids, s.Mid)
	}
	var exists []int64
	db.Mdb.Model(&SearchInfo{}).Where("mid IN ?", mids).Pluck("mid", &exists)
	existMap := make(map[int64]bool, len(exists))
	for _, id := range exists {
		existMap[id] = true
	}
	var insert []SearchInfo
	for _, s := range sl {
		if existMap[s.Mid] {
			continue
		}
		BatchHandleSearchTag(s)
		insert = append(insert, s)
	}
	if len(insert) <= 0 {
		return
	}
	if err := db.Mdb.CreateInBatches(&insert, 200).Error; err != nil {
		log.Println("Lưu thông tin tìm kiếm phim thất bại: ", err)
	}
}

func ExistSearchInfo(mid int64) bool {
	var count int64
	db.Mdb.Model(&SearchInfo{}).Where("mid = ?", mid).Count(&count)
	return count > 0
}


func GetHotMovieByPid(pid int64, page *Page) []SearchInfo {
	var s []SearchInfo
	t := time.Now().AddDate(0, -1, 0).Unix()
	if err := db.Mdb.Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).
		Where("pid = ? AND update_stamp > ?", pid, t).Order("year DESC, hits DESC").Find(&s).Error; err != nil {
		log.Println(err)
		return nil
	}
	return s
}

func GetHotMovieByCid(cid int64, page *Page) []SearchInfo {
	var s []SearchInfo
	t := time.Now().AddDate(0, -1, 0).Unix()
	if err := db.Mdb.Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).
		Where("cid = ? AND update_stamp > ?", cid, t).Order("year DESC, hits DESC").Find(&s).Error; err != nil {
		log.Println(err)
		return nil
	}
	return s
}

func likeKeyword(keyword string) string {
	return fmt.Sprintf("%%%s%%", keyword)
}

func SearchFilmKeyword(keyword string, page *Page) []int64 {
	var ids []int64
	kw := likeKeyword(keyword)
	cond := "(name LIKE ? OR sub_title LIKE ?)"
	var count int64
	db.Mdb.Model(&SearchInfo{}).Where(cond, kw, kw).Count(&count)
	page.Total = int(count)
	if page.PageSize > 0 {
		page.PageCount = int((page.Total + page.PageSize - 1) / page.PageSize)
	}
	db.Mdb.Model(&SearchInfo{}).Limit(page.PageSize).Offset((page.Current-1)*page.PageSize).Select("mid").
		Where(cond, kw, kw).Order("year DESC, update_stamp DESC").Find(&ids)
	return ids
}

func GetSearchInfosByTags(st SearchTagsVO, page *Page) []int64 {
	var s SearchInfo
	qw := db.Mdb.Table(s.TableName()).Select(fmt.Sprintf("%s.mid", s.TableName()))
	t := reflect.TypeOf(st)
	v := reflect.ValueOf(st)
	for i := 0; i < t.NumField(); i++ {
		value := v.Field(i).Interface()
		if param.IsEmpty(value) {
			continue
		}
		var ts []string
		if str, flag := value.(string); flag && strings.EqualFold(str, "other") {
			for _, tag := range GetTagsByTitle(st.Pid, t.Field(i).Name) {
				ts = append(ts, strings.Split(tag, ":")[1])
			}
		}
		k := strings.ToLower(t.Field(i).Name)
		switch k {
		case "pid", "cid", "year":
			qw = qw.Where(fmt.Sprintf("%s = ?", k), value)
		case "area", "language":
			if strings.EqualFold(fmt.Sprint(value), "other") {
				if len(ts) > 0 {
					qw = qw.Where(fmt.Sprintf("%s NOT IN ?", k), ts)
				}
				break
			}
			fv := fmt.Sprint(value)
			if k == "area" {
				if n, ok := vi.NormalizeArea(fv); ok {
					fv = n
				}
			} else if n, ok := vi.NormalizeLanguage(fv); ok {
				fv = n
			}
			qw = qw.Where(fmt.Sprintf("%s = ?", k), fv)
		case "plot":
			if strings.EqualFold(fmt.Sprint(value), "other") {
				for _, tag := range ts {
					qw = qw.Where("class_tag NOT LIKE ?", likeKeyword(tag))
				}
				break
			}
			pv := fmt.Sprint(value)
			if n, ok := vi.NormalizePlot(pv); ok {
				pv = n
			}
			qw = qw.Where("class_tag LIKE ?", likeKeyword(pv))
		case "sort":
			qw = qw.Order(parseSortOrder(fmt.Sprint(value)))
		default:
			break
		}
	}
	GetPage(qw, page)
	var ids []int64
	if err := qw.Limit(page.PageSize).Offset((page.Current - 1) * page.PageSize).Find(&ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	return ids
}

var sortFields = map[string]bool{
	"update_stamp":  true,
	"hits":          true,
	"score":         true,
	"release_stamp": true,
	"year":          true,
}

func parseSortOrder(value string) string {
	if !sortFields[value] {
		return "update_stamp DESC"
	}
	if value == "release_stamp" {
		return "year DESC, release_stamp DESC"
	}
	return fmt.Sprintf("%s DESC", value)
}

func GetMovieListBySort(t int, pid int64, page *Page) []MovieBasicInfo {
	var ids []int64
	qw := db.Mdb.Model(&SearchInfo{}).Select("mid").Where("pid = ?", pid).Limit(page.PageSize).
		Offset((page.Current - 1) * page.PageSize)
	switch t {
	case 0:
		qw = qw.Order("release_stamp DESC")
	case 1:
		qw = qw.Order("hits DESC")
	case 2:
		qw = qw.Order("update_stamp DESC")
	}
	if err := qw.Find(&ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	return GetBasicInfoByIds(ids)
}

func rankPeriodStart(period string) int64 {
	switch strings.ToLower(period) {
	case "week", "weekly":
		return time.Now().AddDate(0, 0, -7).Unix()
	case "month", "monthly":
		return time.Now().AddDate(0, -1, 0).Unix()
	default:
		return 0
	}
}

func GetRankList(period string, page *Page) []SearchInfo {
	return rankRows(period, page, true)
}

func rankRows(period string, page *Page, withTotal bool) []SearchInfo {
	qw := db.Mdb.Model(&SearchInfo{})
	if start := rankPeriodStart(period); start > 0 {
		qw = qw.Where("update_stamp >= ?", start)
	}
	if withTotal {
		GetPage(qw, page)
	}
	var sl []SearchInfo
	if err := qw.Order("hits DESC, update_stamp DESC").Limit(page.PageSize).
		Offset((page.Current - 1) * page.PageSize).Find(&sl).Error; err != nil {
		log.Println(err)
		return nil
	}
	if len(sl) <= 0 && rankPeriodStart(period) > 0 {
		return rankRows("", page, withTotal)
	}
	return sl
}

func GetRankTop(period string, limit int) []SearchInfo {
	if limit <= 0 {
		limit = config.DefaultRankSize
	}
	page := Page{PageSize: limit, Current: 1}
	return rankRows(period, &page, false)
}

func HomeMovieIDs(category *CategoryTree, limit int) []int64 {
	q := db.Mdb.Model(&SearchInfo{})
	if category == nil {
		q = q.Order("update_stamp DESC, id DESC")
	} else {
		if category.Children != nil {
			q = q.Where("pid = ?", category.Id)
		} else {
			q = q.Where("cid = ?", category.Id)
		}
		q = q.Order("update_stamp DESC")
	}
	var ids []int64
	if err := q.Limit(limit).Pluck("mid", &ids).Error; err != nil {
		log.Println(err)
		return nil
	}
	return ids
}

func GetLatestSearchInfos(page *Page) []SearchInfo {
	if page.PageSize <= 0 {
		page.PageSize = config.DefaultRankSize
	}
	if page.Current <= 0 {
		page.Current = 1
	}
	GetPage(db.Mdb.Model(&SearchInfo{}), page)
	var sl []SearchInfo
	if err := db.Mdb.Order("update_stamp DESC, id DESC").Limit(page.PageSize).
		Offset((page.Current - 1) * page.PageSize).Find(&sl).Error; err != nil {
		log.Println(err)
		return nil
	}
	return sl
}


const (
	RemarkFilterCompleted = "completed"
	RemarkFilterOngoing   = "ongoing"
)

var (
	emptyRemarkValues = []string{
		"-", "—", "–", "n/a", "na", "none", "null", "unknown", "không rõ", "?",
	}

	completedRemarkExact = []string{
		"hoàn thành", "đã hoàn thành", "hoàn tất", "đã hoàn tất",
		"trọn bộ", "full bộ", "kết thúc", "đã kết thúc",
		"tập cuối", "hết", "xong", "đã xong", "chính thức kết thúc",
		"completed", "complete", "finished", "ended", "end", "the end",
		"done", "final", "finale", "series finale", "season finale",
		"final episode", "full season", "full series", "all episodes",
		"complete series", "complete season",
	}

	completedRemarkPrefixes = []string{
		"hoàn thành", "đã hoàn thành", "hoàn tất", "đã hoàn tất",
		"trọn bộ", "full bộ", "đã kết thúc", "tập cuối",
		"completed", "finished", "complete ", "complete(",
		"final episode", "series finale", "season finale",
	}

	completedRemarkContains = []string{
		"(hoàn thành)", "(hoàn tất)", "(trọn bộ)", "(tập cuối)",
		"(completed)", "(finished)", "(full)", "(end)", "(final)",
		"[hoàn thành]", "[hoàn tất]", "[trọn bộ]",
		"[completed]", "[full]", "[end]", "[final]",
		" tập cuối", " final episode", " series finale", " season finale",
	}

	completedRemarkSuffixes = []string{
		" end", "-end", " final", "-final", " hoàn thành", " hoàn tất", " completed", " finished",
	}

	qualityRemarkExact = []string{
		"full", "fullhd", "full hd", "hd", "fhd", "uhd", "sd",
		"cam", "hdcam", "hdts", "ts", "tc", "scr",
		"dvdrip", "hdrip", "webrip", "web-dl", "webdl",
		"bluray", "blu-ray", "remux", "2k", "4k", "hdr",
		"1080p", "720p", "480p", "360p",
	}

	qualityRemarkPrefixes = []string{
		"full ", "full(", "full-", "full/", "fullhd ", "full hd ",
		"hd ", "hd(", "hd-", "hd/", "fhd ", "uhd ", "sd ",
		"cam ", "hdcam ", "bluray ", "blu-ray ",
		"web-dl ", "webdl ", "webrip ",
		"4k ", "2k ", "1080p ", "720p ", "480p ",
	}

	episodeMarkerContains = []string{
		"tập", "episode", " ep ", "(ep", "-ep", "ep.", "chap", "chương",
	}

	ongoingOrUpcomingExact = []string{
		"tba", "tbd", "tbc", "airing", "on air", "to be continued", "chờ cập nhật",
	}

	ongoingOrUpcomingContains = []string{
		"chưa hoàn thành", "chưa hoàn tất", "chưa full", "chưa kết thúc",
		"chưa xong", "chưa ra", "chưa chiếu", "không hoàn thành",
		"đang cập nhật", "đang chiếu", "đang ra", "cập nhật", "chờ cập nhật",
		"sắp chiếu", "sắp ra mắt",
		"incomplete", "unfinished", "uncompleted",
		"not completed", "not complete", "not finished",
		"ongoing", "updating", "update to", "in progress",
		"ending soon", "coming soon", "upcoming", "to be continued",
		"trailer", "teaser", "preview",
	}
)

func normalizeRemarkFilter(raw string) string {
	v := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	switch v {
	case "", "all", "tất cả", "tat ca":
		return ""
	case RemarkFilterCompleted, "complete", "finished", "ended", "done", "full",
		"hoàn thành", "đã hoàn thành", "hoàn tất", "đã hoàn tất", "trọn bộ", "kết thúc", "đã kết thúc",
		"hoan thanh", "da hoan thanh", "hoan tat", "tron bo":
		return RemarkFilterCompleted
	case RemarkFilterOngoing, "updating", "incomplete", "unfinished", "airing", "in progress", "in_progress",
		"chưa hoàn thành", "đang cập nhật", "đang chiếu", "đang ra", "chưa kết thúc",
		"chua hoan thanh", "dang cap nhat":
		return RemarkFilterOngoing
	default:
		return "invalid"
	}
}

func buildLikeOrClause(col string, patterns []string) (string, []any) {
	clauses := make([]string, 0, len(patterns))
	args := make([]any, 0, len(patterns))
	for _, p := range patterns {
		clauses = append(clauses, col+" LIKE ?")
		args = append(args, p)
	}
	return "(" + strings.Join(clauses, " OR ") + ")", args
}

func prefixPatterns(items []string) []string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = s + "%"
	}
	return out
}

func containsPatterns(items []string) []string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = "%" + s + "%"
	}
	return out
}

func suffixPatterns(items []string) []string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = "%" + s
	}
	return out
}

func applyRemarkFilter(query *gorm.DB, raw string) *gorm.DB {
	const col = "LOWER(TRIM(remarks))"
	filter := normalizeRemarkFilter(raw)
	if filter == "" {
		return query
	}
	if filter == "invalid" {
		return query.Where("1 = 0")
	}

	query = query.Where("remarks IS NOT NULL AND TRIM(remarks) <> '' AND "+col+" NOT IN ?", emptyRemarkValues)

	strongPrefixExpr, strongPrefixArgs := buildLikeOrClause(col, prefixPatterns(completedRemarkPrefixes))
	strongContainExpr, strongContainArgs := buildLikeOrClause(col, containsPatterns(completedRemarkContains))
	strongSuffixExpr, strongSuffixArgs := buildLikeOrClause(col, suffixPatterns(completedRemarkSuffixes))

	qualityPrefixExpr, qualityPrefixArgs := buildLikeOrClause(col, prefixPatterns(qualityRemarkPrefixes))
	episodeContainExpr, episodeContainArgs := buildLikeOrClause(col, containsPatterns(episodeMarkerContains))
	ongoingContainExpr, ongoingContainArgs := buildLikeOrClause(col, containsPatterns(ongoingOrUpcomingContains))

	strongExpr := fmt.Sprintf("(%s IN ? OR %s OR %s OR %s)", col, strongPrefixExpr, strongContainExpr, strongSuffixExpr)
	strongArgs := make([]any, 0, 1+len(strongPrefixArgs)+len(strongContainArgs)+len(strongSuffixArgs))
	strongArgs = append(strongArgs, completedRemarkExact)
	strongArgs = append(strongArgs, strongPrefixArgs...)
	strongArgs = append(strongArgs, strongContainArgs...)
	strongArgs = append(strongArgs, strongSuffixArgs...)

	qualityExpr := fmt.Sprintf("((%s IN ? OR %s) AND NOT %s)", col, qualityPrefixExpr, episodeContainExpr)
	qualityArgs := make([]any, 0, 1+len(qualityPrefixArgs)+len(episodeContainArgs))
	qualityArgs = append(qualityArgs, qualityRemarkExact)
	qualityArgs = append(qualityArgs, qualityPrefixArgs...)
	qualityArgs = append(qualityArgs, episodeContainArgs...)

	ongoingExpr := fmt.Sprintf("(%s IN ? OR %s)", col, ongoingContainExpr)
	ongoingArgs := make([]any, 0, 1+len(ongoingContainArgs))
	ongoingArgs = append(ongoingArgs, ongoingOrUpcomingExact)
	ongoingArgs = append(ongoingArgs, ongoingContainArgs...)

	completedExpr := fmt.Sprintf("((%s OR %s) AND NOT %s)", strongExpr, qualityExpr, ongoingExpr)
	completedArgs := make([]any, 0, len(strongArgs)+len(qualityArgs)+len(ongoingArgs))
	completedArgs = append(completedArgs, strongArgs...)
	completedArgs = append(completedArgs, qualityArgs...)
	completedArgs = append(completedArgs, ongoingArgs...)

	switch filter {
	case RemarkFilterCompleted:
		return query.Where(completedExpr, completedArgs...)
	case RemarkFilterOngoing:
		return query.Where("NOT "+completedExpr, completedArgs...)
	default:
		return query.Where("1 = 0")
	}
}

func GetSearchPage(s SearchVo) []SearchInfo {
	query := db.Mdb.Model(&SearchInfo{})
	if s.Name != "" {
		kw := likeKeyword(s.Name)
		query = query.Where("(name LIKE ? OR sub_title LIKE ?)", kw, kw)
	}
	if s.Cid > 0 {
		query = query.Where("cid = ?", s.Cid)
	} else if s.Pid > 0 {
		query = query.Where("pid = ?", s.Pid)
	}
	if s.Plot != "" {
		pv := s.Plot
		if n, ok := vi.NormalizePlot(pv); ok {
			pv = n
		}
		query = query.Where("class_tag LIKE ?", likeKeyword(pv))
	}
	if s.Area != "" {
		av := s.Area
		if n, ok := vi.NormalizeArea(av); ok {
			av = n
		}
		query = query.Where("area = ?", av)
	}
	if s.Language != "" {
		lv := s.Language
		if n, ok := vi.NormalizeLanguage(lv); ok {
			lv = n
		}
		query = query.Where("language = ?", lv)
	}
	if int(s.Year) > time.Now().Year()-12 {
		query = query.Where("year = ?", s.Year)
	}
	query = applyRemarkFilter(query, s.Remarks)
	if s.BeginTime > 0 {
		query = query.Where("update_stamp >= ? ", s.BeginTime)
	}
	if s.EndTime > 0 {
		query = query.Where("update_stamp <= ? ", s.EndTime)
	}

	GetPage(query, s.Paging)
	var sl []SearchInfo
	if err := query.Limit(s.Paging.PageSize).Offset((s.Paging.Current - 1) * s.Paging.PageSize).
		Order("update_stamp DESC").Find(&sl).Error; err != nil {
		log.Println(err)
		return nil
	}
	return sl
}

func GetSearchInfoById(id int64) *SearchInfo {
	s := SearchInfo{}
	if err := db.Mdb.First(&s, id).Error; err != nil {
		log.Println(err)
		return nil
	}
	return &s
}

func GetSearchInfoByMid(mid int64) *SearchInfo {
	s := SearchInfo{}
	if err := db.Mdb.Where("mid = ?", mid).First(&s).Error; err != nil {
		return nil
	}
	return &s
}

func DelFilmSearch(id int64) error {
	if err := db.Mdb.Delete(&SearchInfo{}, id).Error; err != nil {
		log.Println(err)
		return err
	}
	ClearPublicCache()
	return nil
}

func ShieldFilmSearch(cid int64) error {
	if err := db.Mdb.Where("cid = ?", cid).Delete(&SearchInfo{}).Error; err != nil {
		log.Println(err)
		return err
	}
	return nil
}

func RecoverFilmSearch(cid int64) error {
	if err := db.Mdb.Model(&SearchInfo{}).Unscoped().Where("cid = ?", cid).Update("deleted_at", nil).Error; err != nil {
		log.Println(err)
		return err
	}
	return nil
}


func DataCache(key string, data map[string]interface{}) {
	val, _ := json.Marshal(data)
	if err := KVSet(key, string(val), config.IndexCacheExpired); err != nil {
		log.Println("Save DataCache Failed: ", err)
	}
}

func GetCacheData(key string) map[string]interface{} {
	data := make(map[string]interface{})
	val := KVGet(key)
	if len(val) <= 0 {
		return nil
	}
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return nil
	}
	return data
}

func RemoveCache(key string) {
	KVDel(key)
}


func FindFilmIds(params map[string]string, page *Page) ([]int64, error) {
	var ids []int64
	query := db.Mdb.Model(&SearchInfo{}).Select("mid")
	for k, v := range params {
		if len(v) <= 0 {
			continue
		}
		switch k {
		case "t":
			if cid, err := strconv.ParseInt(v, 10, 64); err == nil {
				query = query.Where("cid = ?", cid)
			}
		case "wd":
			kw := likeKeyword(v)
			query = query.Where("(name LIKE ? OR sub_title LIKE ?)", kw, kw)
		case "h":
			if h, err := strconv.ParseInt(v, 10, 64); err == nil {
				query = query.Where("update_stamp >= ?", time.Now().Unix()-h*3600)
			}
		}
	}
	var count int64
	query.Count(&count)
	page.Total = int(count)
	if page.PageSize > 0 {
		page.PageCount = (page.Total + page.PageSize - 1) / page.PageSize
	}
	offset := (page.Current - 1) * page.PageSize
	if offset < 0 {
		offset = 0
	}
	err := query.Limit(page.PageSize).Offset(offset).Order("update_stamp DESC").Find(&ids).Error
	return ids, err
}
