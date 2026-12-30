package system

import (
	"encoding/json"
	"fmt"
	"net/url"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/db"

	"gorm.io/gorm"
)

const (
	juliangSourceMigrationKey     = "migration.collect.juliang.v1"
	juliangPlayerMigrationVersion = "done:jlplayer"
	legacyJuliangURL              = "https://api.juliang.live/api/provide/vod/from/jlm3u8/at/json/"
)

func MigrateJuliangSource() error {
	return db.Mdb.Transaction(func(tx *gorm.DB) error {
		var markers []SysConfig
		if err := tx.Where("key = ?", juliangSourceMigrationKey).Limit(1).Find(&markers).Error; err != nil {
			return err
		}
		if len(markers) > 0 && markers[0].Value != "done" {
			return nil
		}
		var configs []SysConfig
		if err := tx.Where("key = ?", config.FilmSourceListKey).Limit(1).Find(&configs).Error; err != nil {
			return err
		}
		var old []FilmSource
		if len(configs) > 0 && configs[0].Value != "" {
			if err := json.Unmarshal([]byte(configs[0].Value), &old); err != nil {
				return fmt.Errorf("Không phân tích được cấu hình nguồn thu thập, chưa thực hiện chuyển đổi: %w", err)
			}
		}
		if len(markers) > 0 {
			for i, source := range old {
				if source.Grade != MasterCollect || source.Uri != legacyJuliangURL || source.CollectType != CollectVideo || source.ResultModel != JsonResult {
					continue
				}
				old[i].Uri = util.JuliangAPIURL
				data, err := json.Marshal(old)
				if err != nil {
					return err
				}
				if err := tx.Model(&configs[0]).Update("value", string(data)).Error; err != nil {
					return err
				}
				break
			}
			return tx.Save(&SysConfig{Key: juliangSourceMigrationKey, Value: juliangPlayerMigrationVersion}).Error
		}
		source := FilmSource{Name: "Juliang", Uri: util.JuliangAPIURL, Grade: MasterCollect,
			ResultModel: JsonResult, CollectType: CollectVideo, State: false, Interval: 2000}
		found := false
		for _, s := range old {
			if util.IsJuliangAPI(s.Uri) && s.Id != "" {
				if !found || s.Grade == MasterCollect {
					source = s
					found = true
				}
				if s.Grade == MasterCollect {
					break
				}
			}
		}
		if source.Id == "" {
			source.Id = util.GenerateSalt()
		}
		u, _ := url.Parse(source.Uri)
		canonical, _ := url.Parse(util.JuliangAPIURL)
		canonical.RawQuery = u.RawQuery
		source.Uri = canonical.String()
		source.Name = "Juliang"
		source.ResultModel, source.CollectType = JsonResult, CollectVideo
		source.Grade = MasterCollect
		source.State = false
		data, err := json.Marshal([]FilmSource{source})
		if err != nil {
			return err
		}
		if err = tx.Save(&SysConfig{Key: config.FilmSourceListKey, Value: string(data)}).Error; err != nil {
			return err
		}
		for _, s := range old {
			if s.Id != source.Id {
				if err = tx.Where("key = ?", categoryMappingKeyPrefix+s.Id).Delete(&SysConfig{}).Error; err != nil {
					return err
				}
			}
		}
		return tx.Save(&SysConfig{Key: juliangSourceMigrationKey, Value: juliangPlayerMigrationVersion}).Error
	})
}
