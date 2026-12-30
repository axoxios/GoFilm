package system

import (
	"log"
	"server/config"
	"server/plugin/db"

	"gorm.io/gorm"
)

type FailureRecord struct {
	gorm.Model
	OriginId    string       `json:"originId"`
	OriginName  string       `json:"originName"`
	Uri         string       `json:"uri"`
	CollectType ResourceType `json:"collectType"`
	Params      string       `json:"params"`
	Hour   int    `json:"hour"`
	Cause  string `json:"cause"`
	Status int    `json:"status"`
}

func (fr FailureRecord) TableName() string {
	return config.FailureRecordTableName
}

func CreateFailureRecordTable() {
	var fl = &FailureRecord{}
	if !db.Mdb.Migrator().HasTable(fl) {
		if err := db.Mdb.AutoMigrate(fl); err != nil {
			log.Println("Create Table failure_record failed:", err)
		}
	}
}

func SaveFailureRecord(fl FailureRecord) {
	err := db.Mdb.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&fl).Error; err != nil {
			log.Println("Add failure record failed:", err)
			return err
		}
		return nil
	})
	if err != nil {
		log.Println("Save failure record affairs failed:", err)
	}
}

func FailureRecordList(vo RecordRequestVo) []FailureRecord {
	qw := db.Mdb.Model(&FailureRecord{})
	if vo.OriginId != "" {
		qw = qw.Where("origin_id = ?", vo.OriginId)
	}
	if !vo.BeginTime.IsZero() && !vo.EndTime.IsZero() {
		qw = qw.Where("created_at BETWEEN ? AND ?", vo.BeginTime, vo.EndTime)
	}
	if vo.Status >= 0 {
		qw = qw.Where("status = ?", vo.Status)
	}

	GetPage(qw, vo.Paging)
	var list []FailureRecord
	if err := qw.Limit(vo.Paging.PageSize).Offset((vo.Paging.Current - 1) * vo.Paging.PageSize).Order("updated_at DESC").Find(&list).Error; err != nil {
		log.Println(err)
		return nil
	}
	return list
}

func FindRecordById(id uint) *FailureRecord {
	var fr FailureRecord
	fr.ID = id
	db.Mdb.First(&fr)
	return &fr
}

func PendingRecord() []FailureRecord {
	var list []FailureRecord
	db.Mdb.Where("(hour > 4320 OR hour < 0) AND status = 1").Find(&list)
	var fr FailureRecord
	db.Mdb.Where("hour > 2 AND hour < 360 AND status = 1").Order("hour DESC, created_at ASC").First(&fr)
	list = append(list, fr)
	return list
}

func ChangeRecord(fr *FailureRecord, status int) {
	h := fr.Hour
	switch {
	case h > 2 && h < 360:
		db.Mdb.Model(&FailureRecord{}).Where("hour > 2 AND hour < 360 AND created_at >= ?", fr.CreatedAt).Update("status", status)
	case h < 0, h > 4320:
		db.Mdb.Model(&FailureRecord{}).Where("id = ?", fr.ID).Update("status", status)
	default:
		break
	}
}

func RetryRecord(id uint, status int64) error {
	fr := FindRecordById(id)
	return db.Mdb.Model(&FailureRecord{}).Where("update_at > ?", fr.UpdatedAt).Update("status", 0).Error

}

func DelDoneRecord() {
	if err := db.Mdb.Where("status = ?", 0).Delete(&FailureRecord{}).Error; err != nil {
		log.Println("Delete failure record failed:", err)
	}
}

func TruncateRecordTable() {
	var s FailureRecord
	if err := db.TruncateTable(s.TableName()); err != nil {
		log.Println("Truncate Record Table Error: ", err)
	}
}
