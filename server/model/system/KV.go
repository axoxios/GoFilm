package system

import (
	"log"
	"server/config"
	"server/plugin/cache"
	"server/plugin/db"
	"time"
)


type SysConfig struct {
	Key       string `gorm:"primaryKey;size:191" json:"key"`
	Value     string `gorm:"type:text" json:"value"`
	ExpiresAt int64  `json:"expiresAt"`
}

func (sc *SysConfig) TableName() string {
	return config.SysConfigTableName
}

func CreateSysConfigTable() {
	if !db.Mdb.Migrator().HasTable(&SysConfig{}) {
		if err := db.Mdb.AutoMigrate(&SysConfig{}); err != nil {
			log.Println("Create Table SysConfig Failed: ", err)
		}
	}
}

func KVSet(key, value string, ttl time.Duration) error {
	item := SysConfig{Key: key, Value: value}
	if ttl > 0 {
		item.ExpiresAt = time.Now().Add(ttl).Unix()
	}
	err := db.Mdb.Save(&item).Error
	if err == nil && (key == config.CategoryTreeKey || key == config.BannersKey) {
		ClearPublicCache()
	}
	return err
}

func KVGet(key string) string {
	if key == config.CategoryTreeKey || key == config.BannersKey {
		value, _ := cache.Remember("config:"+key, 30*time.Minute, func() (string, error) {
			return kvGet(key), nil
		})
		return value
	}
	return kvGet(key)
}

func kvGet(key string) string {
	var items []SysConfig
	if err := db.Mdb.Where("key = ?", key).Limit(1).Find(&items).Error; err != nil || len(items) == 0 {
		return ""
	}
	item := items[0]
	if item.ExpiresAt > 0 && item.ExpiresAt < time.Now().Unix() {
		KVDel(key)
		return ""
	}
	return item.Value
}

func KVExists(key string) bool {
	return len(KVGet(key)) > 0
}

func KVDel(key string) {
	if err := db.Mdb.Where("key = ?", key).Delete(&SysConfig{}).Error; err != nil {
		log.Println("Delete SysConfig Failed: ", err)
		return
	}
	if key == config.CategoryTreeKey || key == config.BannersKey || key == config.IndexCacheKey {
		cache.Invalidate()
	}
}

func ClearPublicCache() {
	cache.Invalidate()
	if err := db.Mdb.Where("key = ?", config.IndexCacheKey).Delete(&SysConfig{}).Error; err != nil {
		log.Println("Delete IndexCache Failed: ", err)
	}
}
