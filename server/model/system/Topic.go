package system

import (
	"log"
	"server/config"
	"server/plugin/db"
	"strconv"
	"strings"

	"gorm.io/gorm"
)


type Topic struct {
	gorm.Model
	Name   string `json:"name" gorm:"size:64"`
	Cover  string `json:"cover" gorm:"type:text"`
	Sort   int    `json:"sort" gorm:"index"`
	Mids   string `json:"mids" gorm:"type:text"`
	Remark string `json:"remark" gorm:"type:text"`
}

func (t *Topic) TableName() string {
	return config.TopicTableName
}

type TopicVo struct {
	Id     uint             `json:"id"`
	Name   string           `json:"name"`
	Cover  string           `json:"cover"`
	Sort   int              `json:"sort"`
	Remark string           `json:"remark"`
	Mids   []int64          `json:"mids"`
	List   []MovieBasicInfo `json:"list"`
	Total  int              `json:"total"`
}

func CreateTopicTable() {
	if !db.Mdb.Migrator().HasTable(&Topic{}) {
		if err := db.Mdb.AutoMigrate(&Topic{}); err != nil {
			log.Println("Create Table Topic Failed: ", err)
		}
	}
}

func ParseTopicMids(mids string) []int64 {
	var ids []int64
	for _, s := range strings.Split(mids, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if id, err := strconv.ParseInt(s, 10, 64); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func JoinTopicMids(ids []int64) string {
	strs := make([]string, 0, len(ids))
	for _, id := range ids {
		strs = append(strs, strconv.FormatInt(id, 10))
	}
	return strings.Join(strs, ",")
}

func GetTopics() []TopicVo {
	var tl []Topic
	db.Mdb.Order("sort ASC, id DESC").Find(&tl)
	var res []TopicVo
	for _, t := range tl {
		res = append(res, TopicVo{Id: t.ID, Name: t.Name, Cover: t.Cover, Sort: t.Sort,
			Remark: t.Remark, Mids: ParseTopicMids(t.Mids), Total: len(ParseTopicMids(t.Mids))})
	}
	return res
}

func GetTopicById(id uint) *TopicVo {
	var t Topic
	if err := db.Mdb.First(&t, id).Error; err != nil {
		log.Println("Find Topic Failed: ", err)
		return nil
	}
	ids := ParseTopicMids(t.Mids)
	return &TopicVo{Id: t.ID, Name: t.Name, Cover: t.Cover, Sort: t.Sort, Remark: t.Remark,
		Mids: ids, List: GetBasicInfoByIds(ids), Total: len(ids)}
}

func SaveTopic(t Topic) error {
	err := db.Mdb.Save(&t).Error
	if err == nil {
		ClearPublicCache()
	}
	return err
}

func DelTopic(id uint) error {
	err := db.Mdb.Delete(&Topic{}, id).Error
	if err == nil {
		ClearPublicCache()
	}
	return err
}
