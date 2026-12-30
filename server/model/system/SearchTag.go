package system

import (
	"fmt"
	"log"
	"regexp"
	"server/config"
	"server/plugin/cache"
	"server/plugin/db"
	"server/plugin/common/vi"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)


type SearchTag struct {
	Id    int64   `gorm:"primaryKey" json:"id"`
	Pid   int64   `gorm:"uniqueIndex:idx_tag_pid_kind_value;not null" json:"pid"`
	Kind  string  `gorm:"uniqueIndex:idx_tag_pid_kind_value;size:32;not null" json:"kind"`
	Name  string  `gorm:"size:64" json:"name"`
	Value string  `gorm:"uniqueIndex:idx_tag_pid_kind_value;size:64;not null" json:"value"`
	Score float64 `gorm:"index" json:"score"`
}

func (st *SearchTag) TableName() string {
	return config.SearchTagTableName
}

func CreateSearchTagTable() {
	if !db.Mdb.Migrator().HasTable(&SearchTag{}) {
		if err := db.Mdb.AutoMigrate(&SearchTag{}); err != nil {
			log.Println("Create Table SearchTag Failed: ", err)
		}
	}
}

var searchTagTitle = map[string]string{
	"Category": "Loại",
	"Plot":     "Thể loại",
	"Area":     "Khu vực",
	"Language": "Ngôn ngữ",
	"Year":     "Năm",
	"Initial":  "Chữ cái đầu",
	"Sort":     "Sắp xếp",
}

func SaveSearchTag(search SearchInfo) {
	if search.Pid <= 0 {
		return
	}
	HandleSearchTags(search.Pid, "Plot", search.ClassTag)
	HandleSearchTags(search.Pid, "Area", search.Area)
	HandleSearchTags(search.Pid, "Language", search.Language)
}

func BatchHandleSearchTag(infos ...SearchInfo) {
	for _, info := range infos {
		SaveSearchTag(info)
	}
}

func HandleSearchTags(pid int64, kind, preTags string) {
	if err := handleSearchTagsDB(db.Mdb, pid, kind, preTags); err != nil {
		log.Println("Save SearchTag Failed: ", err)
	}
}

var tagWhitespace = regexp.MustCompile(`[\s\n\r]+`)

func splitSearchTags(preTags string) []string {
	preTags = tagWhitespace.ReplaceAllString(preTags, "")
	if len(preTags) <= 0 {
		return nil
	}
	sep := ""
	switch {
	case strings.Contains(preTags, "/"):
		sep = "/"
	case strings.Contains(preTags, ","):
		sep = ","
	case strings.Contains(preTags, "，"):
		sep = "，"
	case strings.Contains(preTags, "、"):
		sep = "、"
	}
	if sep == "" {
		return []string{preTags}
	}
	return strings.Split(preTags, sep)
}

func handleSearchTagsDB(database *gorm.DB, pid int64, kind, preTags string) error {
	for _, t := range splitSearchTags(preTags) {
		if err := addSearchTagScoreDB(database, pid, kind, t); err != nil {
			return err
		}
	}
	return nil
}

func addNewFilmTags(tx *gorm.DB, inserts []SearchInfo) error {
	type key struct {
		pid         int64
		kind, value string
	}
	positions := make(map[key]int)
	var tags []SearchTag
	for _, s := range inserts {
		if s.Pid <= 0 {
			continue
		}
		for _, field := range []struct{ kind, value string }{{"Plot", s.ClassTag}, {"Area", s.Area}, {"Language", s.Language}} {
			for _, raw := range splitSearchTags(field.value) {
				value := strings.TrimSpace(raw)
				if value == "" {
					continue
				}
				k := key{s.Pid, field.kind, value}
				if pos, ok := positions[k]; ok {
					tags[pos].Score++
					continue
				}
				positions[k] = len(tags)
				tags = append(tags, SearchTag{Pid: s.Pid, Kind: field.kind, Name: value, Value: value, Score: 1})
			}
		}
	}
	if len(tags) == 0 {
		return nil
	}
	return tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "pid"}, {Name: "kind"}, {Name: "value"}},
		DoUpdates: clause.Assignments(map[string]any{
			"score": gorm.Expr("? + ?", clause.Column{Table: clause.CurrentTable, Name: "score"}, clause.Column{Table: "excluded", Name: "score"}),
			"name":  clause.Column{Table: "excluded", Name: "name"},
		}),
	}).CreateInBatches(&tags, 200).Error
}

func AddSearchTagScore(pid int64, kind, value string) {
	if err := addSearchTagScoreDB(db.Mdb, pid, kind, value); err != nil {
		log.Println("Save SearchTag Failed: ", err)
	}
}

func addSearchTagScoreDB(database *gorm.DB, pid int64, kind, value string) error {
	value = strings.TrimSpace(value)
	if len(value) <= 0 {
		return nil
	}
	tag := SearchTag{Pid: pid, Kind: kind, Name: value, Value: value, Score: 1}
	return database.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "pid"}, {Name: "kind"}, {Name: "value"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"score": gorm.Expr("? + 1", clause.Column{Table: clause.CurrentTable, Name: "score"}),
			"name":  tag.Name,
		}),
	}).Create(&tag).Error
}

func GetTagsByTitle(pid int64, t string) []string {
	var tags []string
	switch t {
	case "Category":
		for _, c := range GetChildrenTree(pid) {
			if c.Show {
				tags = append(tags, fmt.Sprintf("%s:%d", c.Name, c.Id))
			}
		}
	case "Plot", "Area", "Language":
		limit := map[string]int{"Plot": 11, "Area": 12, "Language": 7}[t]
		sl, _ := cache.Remember(fmt.Sprintf("tags:%d:%s", pid, t), 10*time.Minute, func() ([]SearchTag, error) {
			var list []SearchTag
			err := db.Mdb.Where("pid = ? AND kind = ?", pid, t).Order("score DESC, id ASC").Limit(limit).Find(&list).Error
			return list, err
		})
		for _, s := range sl {
			tags = append(tags, fmt.Sprintf("%s:%s", s.Name, s.Value))
		}
	case "Year":
		currentYear := time.Now().Year()
		for i := 0; i < 12; i++ {
			tags = append(tags, fmt.Sprintf("%d:%d", currentYear-i, currentYear-i))
		}
	case "Initial":
		for i := 65; i <= 90; i++ {
			tags = append(tags, fmt.Sprintf("%c:%c", i, i))
		}
	case "Sort":
		tags = []string{"Mới cập nhật:update_stamp", "Độ hot:hits", "Điểm đánh giá:score", "Mới ra mắt:release_stamp"}
	}
	return tags
}

func GetSearchTag(pid int64) map[string]interface{} {
	res := make(map[string]interface{})
	res["titles"] = searchTagTitle
	tagMap := make(map[string]interface{})
	for t := range searchTagTitle {
		tagMap[t] = HandleTagStr(t, GetTagsByTitle(pid, t)...)
	}
	res["tags"] = tagMap
	res["sortList"] = []string{"Category", "Plot", "Area", "Language", "Year", "Sort"}
	return res
}

func GetSearchOptions(pid int64) map[string]interface{} {
	tagMap := make(map[string]interface{})
	for _, t := range []string{"Plot", "Area", "Language", "Year"} {
		tagMap[t] = HandleTagStr(t, GetTagsByTitle(pid, t)...)
	}
	return tagMap
}

func HandleTagStr(title string, tags ...string) []map[string]string {
	var r []map[string]string
	if !strings.EqualFold(title, "Sort") {
		r = append(r, map[string]string{
			"Name":  "Tất cả",
			"Value": "",
		})
	}
	seen := make(map[string]struct{}, len(tags))
	for _, t := range tags {
		if sl := strings.SplitN(t, ":", 2); len(sl) > 1 {
			name := strings.TrimSpace(sl[0])
			val := strings.TrimSpace(sl[1])
			switch {
			case strings.EqualFold(title, "Area"):
				if n, ok := vi.NormalizeArea(name); ok {
					name = n
				}
				if v, ok := vi.NormalizeArea(val); ok {
					val = v
				}
			case strings.EqualFold(title, "Language"):
				if n, ok := vi.NormalizeLanguage(name); ok {
					name = n
				}
				if v, ok := vi.NormalizeLanguage(val); ok {
					val = v
				}
			case strings.EqualFold(title, "Plot"), strings.EqualFold(title, "Category"):
				if n, ok := vi.NormalizePlot(name); ok {
					name = n
				}
				if v, ok := vi.NormalizePlot(val); ok {
					val = v
				}
			}
			key := vi.FoldVietnamese(val)
			if key == "" {
				key = vi.FoldVietnamese(name)
			}
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			r = append(r, map[string]string{
				"Name":  name,
				"Value": val,
			})
		}
	}
	if !strings.EqualFold(title, "Sort") && !strings.EqualFold(title, "Year") && !strings.EqualFold(title, "Category") {
		r = append(r, map[string]string{
			"Name":  "Khác",
			"Value": "other",
		})
	}
	return r
}
