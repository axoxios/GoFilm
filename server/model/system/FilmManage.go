package system

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrFilmConflict = errors.New("Phiên bản phim đã cũ, vui lòng tải lại rồi thử lại")

// 编辑和采集共用短事务写守卫，避免刚读取的版本在保存前被其他写入覆盖。
// SQLite 和 InnoDB 都通过先更新这一行取得写锁，不持锁发起网络请求。
type FilmWriteGuard struct {
	ID      int `gorm:"primaryKey"`
	Version int64
}

var filmWriteMutex sync.Mutex

func WithFilmWrite(database *gorm.DB, fn func(*gorm.DB) error) error {
	filmWriteMutex.Lock()
	defer filmWriteMutex.Unlock()
	return database.Transaction(func(tx *gorm.DB) error {
		r := tx.Model(&FilmWriteGuard{}).Where("id = 1").UpdateColumn("version", gorm.Expr("version + 1"))
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected != 1 {
			return errors.New("Cơ chế bảo vệ ghi phim chưa được khởi tạo")
		}
		return fn(tx)
	})
}

// 只初始化编辑需要的来源、版本及写守卫，不扫描片库或生成查重索引。
func InitFilmManage(database *gorm.DB) error {
	if err := database.AutoMigrate(&MovieDetail{}, &FilmWriteGuard{}); err != nil {
		return err
	}
	return database.Clauses(clause.OnConflict{DoNothing: true}).Create(&FilmWriteGuard{ID: 1}).Error
}

func syncFilmSearch(tx *gorm.DB, m MovieDetail) error {
	return syncSearchBatch(tx, []MovieDetail{m})
}

// mid 在检索表中不唯一。按主键更新所有历史行，保留创建时间和软删除状态。
func syncSearchBatch(tx *gorm.DB, movies []MovieDetail) error {
	mids := make([]int64, 0, len(movies))
	for _, m := range movies {
		mids = append(mids, m.Mid)
	}
	var rows []SearchInfo
	if err := tx.Unscoped().Select("id", "mid").Where("mid IN ?", mids).Find(&rows).Error; err != nil {
		return err
	}
	ids := make(map[int64][]uint, len(rows))
	for _, r := range rows {
		ids[r.Mid] = append(ids[r.Mid], r.ID)
	}
	var inserts, updates []SearchInfo
	for _, m := range movies {
		s := ConvertSearchInfo(m)
		s.Year, _ = strconv.ParseInt(m.Year, 10, 64)
		if len(ids[m.Mid]) == 0 {
			inserts = append(inserts, s)
			continue
		}
		for _, id := range ids[m.Mid] {
			s.ID = id
			updates = append(updates, s)
		}
	}
	if len(updates) > 0 {
		conflict := clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoUpdates: clause.AssignmentColumns([]string{
			"cid", "pid", "name", "sub_title", "c_name", "class_tag", "area", "language", "year", "initial", "score", "hits", "update_stamp", "state", "remarks", "release_stamp", "updated_at",
		})}
		if err := tx.Clauses(conflict).CreateInBatches(&updates, 200).Error; err != nil {
			return err
		}
	}
	if len(inserts) == 0 {
		return nil
	}
	if err := tx.CreateInBatches(&inserts, 200).Error; err != nil {
		return err
	}
	if !tx.Migrator().HasTable(&SearchTag{}) {
		return nil
	}
	return addNewFilmTags(tx, inserts)
}

func collectFilmDetails(database *gorm.DB, movies []MovieDetail) error {
	for start := 0; start < len(movies); start += 200 {
		batch := movies[start:min(start+200, len(movies))]
		if err := WithFilmWrite(database, func(tx *gorm.DB) error { return collectFilmBatch(tx, batch) }); err != nil {
			return err
		}
	}
	return nil
}

func collectFilmBatch(tx *gorm.DB, batch []MovieDetail) error {
	mids := make([]int64, 0, len(batch))
	for _, m := range batch {
		mids = append(mids, m.Mid)
	}
	// 只读取合并与检索所需字段，跳过旧播放列表和长文本的反序列化。
	var existing []MovieDetail
	if err := tx.Select("id, mid, source_id, revision, hits, cid, pid, name, sub_title, c_name, area, language, year, initial, release_date").Where("mid IN ?", mids).Find(&existing).Error; err != nil {
		return err
	}
	byID := make(map[int64]MovieDetail, len(batch))
	for _, m := range existing {
		byID[m.Mid] = m
	}
	// 按输入顺序合并重复 mid，保留每次采集的版本递增和最高热度。
	for _, incoming := range batch {
		if old, ok := byID[incoming.Mid]; ok {
			if old.SourceID != "" && old.SourceID != incoming.SourceID {
				return errors.New("Cùng một mid thuộc các nguồn thu thập khác nhau, từ chối ghi đè")
			}
			// 保留原有采集更新字段策略，不推断历史来源，不覆盖手工修改的名称与分类。
			old.PlayList, old.PlayFrom, old.DownloadList = incoming.PlayList, incoming.PlayFrom, incoming.DownloadList
			old.Remarks, old.State, old.UpdateTime = incoming.Remarks, incoming.State, incoming.UpdateTime
			old.AddTime, old.DbScore = incoming.AddTime, incoming.DbScore
			// 热度只增不减: 源站热度恒为 0 时会清掉手动设置的热度, 仅当源站热度更高时才更新。
			if incoming.Hits > old.Hits {
				old.Hits = incoming.Hits
			}
			old.Picture, old.Content, old.ClassTag = incoming.Picture, incoming.Content, incoming.ClassTag
			incoming = old
		} else {
			incoming.Id, incoming.Revision = 0, 0
		}
		incoming.Revision++

		byID[incoming.Mid] = incoming
	}
	var inserts, updates []MovieDetail
	merged := make([]MovieDetail, 0, len(byID))
	for _, mid := range mids {
		m, ok := byID[mid]
		if !ok {
			continue
		}
		delete(byID, mid)
		merged = append(merged, m)
		if m.Id == 0 {
			inserts = append(inserts, m)
		} else {
			updates = append(updates, m)
		}
	}
	if len(inserts) > 0 {
		if err := tx.Create(&inserts).Error; err != nil {
			return err
		}
	}
	if len(updates) > 0 {
		conflict := clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoUpdates: clause.AssignmentColumns([]string{
			"play_list", "play_from", "download_list", "remarks", "state", "update_time", "add_time", "db_score", "hits", "picture", "content", "class_tag", "revision",
		})}
		if err := tx.Clauses(conflict).Create(&updates).Error; err != nil {
			return err
		}
	}
	return syncSearchBatch(tx, merged)
}

// 管理 API 的整数以十进制字符串传输，避免大 ID 被 JavaScript 转为浮点数。
type FilmValues MovieDetail

var filmStringFields = []string{"id", "mid", "cid", "pid", "dbId", "hits", "addTime"}

func (v FilmValues) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(MovieDetail(v))
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(b, &fields); err != nil {
		return nil, err
	}
	m := MovieDetail(v)
	values := []int64{m.Id, m.Mid, m.Cid, m.Pid, m.DbId, m.Hits, m.AddTime}
	for i, key := range filmStringFields {
		fields[key], _ = json.Marshal(strconv.FormatInt(values[i], 10))
	}
	return json.Marshal(fields)
}

func (v *FilmValues) UnmarshalJSON(b []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}
	// 编辑提交完整原值，缺字段时拒绝保存，避免意外清空未加载的资料。
	typ := reflect.TypeOf(MovieDetail{})
	for i := 0; i < typ.NumField(); i++ {
		key := strings.Split(typ.Field(i).Tag.Get("json"), ",")[0]
		if key == "-" {
			continue
		}
		raw, ok := fields[key]
		if !ok || (string(raw) == "null" && typ.Field(i).Type.Kind() != reflect.Slice) {
			return fmt.Errorf("Thiếu trường %s", key)
		}
	}
	for i, key := range filmStringFields {
		var s string
		if err := json.Unmarshal(fields[key], &s); err != nil {
			return fmt.Errorf("%s phải là chuỗi thập phân", key)
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("%s không hợp lệ", key)
		}
		if i > 1 {
			fields[key] = json.RawMessage(strconv.FormatInt(n, 10))
		}
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	var m MovieDetail
	if err = json.Unmarshal(normalized, &m); err != nil {
		return err
	}
	*v = FilmValues(m)
	return nil
}

func validateFilm(m *MovieDetail, old MovieDetail, tree CategoryTree, sources []FilmSource) error {
	if m.Id != old.Id || m.Mid != old.Mid || m.Revision != old.Revision {
		return ErrFilmConflict
	}
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("Tên phim không được để trống")
	}
	if m.DbId < 0 || m.Hits < 0 || m.AddTime < 0 {
		return errors.New("ID Douban, độ hot và dấu thời gian thêm phải là số nguyên không âm")
	}
	found := false
	var visit func(*CategoryTree, int64)
	visit = func(t *CategoryTree, top int64) {
		if t == nil || t.Category == nil {
			return
		}
		if t.Id != 0 && top == 0 {
			top = t.Id
		}
		if t.Id == m.Cid && t.Id != 0 {
			m.Pid, m.CName, found = top, t.Name, true
		}
		for _, child := range t.Children {
			visit(child, top)
		}
	}
	visit(&tree, 0)
	if !found {
		return errors.New("Danh mục phim không tồn tại")
	}
	if m.SourceID != "" && m.SourceID != old.SourceID {
		valid := false
		for _, s := range sources {
			valid = valid || s.Id == m.SourceID
		}
		if !valid {
			return errors.New("Nguồn thu thập không tồn tại")
		}
	}
	if len(m.PlayFrom) != len(m.PlayList) {
		return errors.New("Số nguồn phát và số nhóm phát không khớp nhau")
	}
	if m.DownFrom != "" && len(strings.Split(m.DownFrom, "$$$")) != len(m.DownloadList) {
		return errors.New("Số nguồn tải xuống và số nhóm tải xuống không khớp nhau")
	}
	for _, list := range []MoviePlayList{m.PlayList, m.DownloadList} {
		for _, group := range list {
			for _, item := range group {
				if !filmHTTPURL(item.Link) {
					return errors.New("Địa chỉ tài nguyên chỉ cho phép HTTP(S)")
				}
			}
		}
	}
	if m.Picture != "" && !filmHTTPURL(m.Picture) {
		return errors.New("Địa chỉ poster chỉ cho phép HTTP(S)")
	}
	return nil
}

// BatchManagedFilms 只处理明确选中的影片，整批操作失败时回滚。
// 删除沿用检索表软删除；热度同步详情和检索行，并递增编辑版本。
func BatchManagedFilms(database *gorm.DB, mids []int64, action string) error {
	return WithFilmWrite(database, func(tx *gorm.DB) error {
		var films []MovieDetail
		if err := tx.Where("mid IN ?", mids).Find(&films).Error; err != nil {
			return err
		}
		if len(films) != len(mids) {
			return errors.New("Một số phim không tồn tại, vui lòng làm mới rồi thử lại")
		}
		var count int64
		if err := tx.Model(&SearchInfo{}).Where("mid IN ?", mids).Distinct("mid").Count(&count).Error; err != nil {
			return err
		}
		if count != int64(len(mids)) {
			return errors.New("Một số phim đã bị xóa, vui lòng làm mới rồi thử lại")
		}
		switch action {
		case "delete":
			return tx.Where("mid IN ?", mids).Delete(&SearchInfo{}).Error
		case "reset_hits", "add_hits":
			for _, film := range films {
				var hits int64
				if action == "add_hits" {
					if film.Hits == int64(^uint64(0)>>1) {
						return errors.New("Độ hot của phim đã đạt giới hạn")
					}
					hits = film.Hits + 1
				}
				if err := tx.Model(&MovieDetail{}).Where("mid = ?", film.Mid).
					Updates(map[string]any{"hits": hits, "revision": gorm.Expr("revision + 1")}).Error; err != nil {
					return err
				}
				// 包括屏蔽的检索行，避免分类恢复后回显旧热度，不解除软删除。
				if err := tx.Unscoped().Model(&SearchInfo{}).Where("mid = ?", film.Mid).Update("hits", hits).Error; err != nil {
					return err
				}
			}
			return nil
		default:
			return errors.New("Tham số thao tác hàng loạt không hợp lệ")
		}
	})
}

func filmHTTPURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}

func UpdateManagedFilm(database *gorm.DB, m MovieDetail, tree CategoryTree, sources []FilmSource) (MovieDetail, error) {
	err := WithFilmWrite(database, func(tx *gorm.DB) error {
		var old MovieDetail
		if err := tx.Where("mid = ?", m.Mid).First(&old).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrFilmConflict
			}
			return err
		}
		if err := validateFilm(&m, old, tree, sources); err != nil {
			return err
		}
		m.Revision++
		if err := tx.Save(&m).Error; err != nil {
			return err
		}
		return syncFilmSearch(tx, m)
	})
	return m, err
}
