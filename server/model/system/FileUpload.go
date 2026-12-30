package system

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/db"
	"strings"
	"time"

	"gorm.io/gorm"
)

type FileInfo struct {
	gorm.Model
	Link        string `json:"link" gorm:"type:text"`
	Uid         int    `json:"uid"`
	RelevanceId int64  `json:"relevanceId,string" gorm:"index:idx_file_rid"`
	Type        int    `json:"type"`
	Fid         string `json:"fid"`
	FileType    string `json:"fileType"`
}

type VirtualPicture struct {
	Id   int64  `json:"id,string"`
	Link string `json:"link"`
}

type PictureQueue struct {
	Id        int64  `gorm:"primaryKey" json:"id"`
	Mid       int64  `json:"mid,string"`
	Link      string `json:"link" gorm:"type:text"`
	CreatedAt int64  `json:"createdAt"`
}

func (pq *PictureQueue) TableName() string {
	return config.PictureQueueTableName
}


func (f *FileInfo) TableName() string {
	return config.FileTableName
}

func (f *FileInfo) StoragePath() string {
	var storage string
	switch f.FileType {
	case "jpeg", "jpg", "png", "webp":
		storage = strings.Replace(f.Link, config.FilmPictureAccess, fmt.Sprint(config.FilmPictureUploadDir, "/"), 1)
	default:
	}
	return storage
}

func CreateFileTable() {
	if !ExistFileTable() {
		if err := db.Mdb.AutoMigrate(&FileInfo{}); err != nil {
			log.Println("Create Table FileInfo Failed: ", err)
		}
	}
}

func ExistFileTable() bool {
	return db.Mdb.Migrator().HasTable(&FileInfo{})
}

func SaveGallery(f FileInfo) {
	if err := db.Mdb.Create(&f).Error; err != nil {
		log.Println("Save Gallery Failed: ", err)
	}
}

func ExistFileInfoByRid(rid int64) bool {
	var count int64
	db.Mdb.Model(&FileInfo{}).Where("relevance_id = ?", rid).Count(&count)
	return count > 0
}

func GetFileInfoByRid(rid int64) FileInfo {
	var f FileInfo
	db.Mdb.Where("relevance_id = ?", rid).First(&f)
	return f
}

func GetFileInfoById(id uint) FileInfo {
	var f = FileInfo{}
	db.Mdb.First(&f, id)
	return f
}

func GetFileInfoPage(tl []string, page *Page) []FileInfo {
	var fl []FileInfo
	query := db.Mdb.Model(&FileInfo{}).Where("file_type IN ?", tl).Order("id DESC")
	GetPage(query, page)
	if err := query.Limit(page.PageSize).Offset((page.Current - 1) * page.PageSize).Find(&fl).Error; err != nil {
		log.Println(err)
		return nil
	}
	return fl
}

func DelFileInfo(id uint) {
	db.Mdb.Unscoped().Delete(&FileInfo{}, id)
}


func CreatePictureQueueTable() {
	if !db.Mdb.Migrator().HasTable(&PictureQueue{}) {
		if err := db.Mdb.AutoMigrate(&PictureQueue{}); err != nil {
			log.Println("Create Table PictureQueue Failed: ", err)
		}
	}
}

func SaveVirtualPic(pl []VirtualPicture) error {
	if len(pl) <= 0 {
		return nil
	}
	var ql []PictureQueue
	now := time.Now().Unix()
	for _, p := range pl {
		if len(p.Link) <= 0 {
			continue
		}
		ql = append(ql, PictureQueue{Mid: p.Id, Link: p.Link, CreatedAt: now})
	}
	if len(ql) <= 0 {
		return nil
	}
	return db.Mdb.CreateInBatches(&ql, 100).Error
}

func SyncFilmPicture() {
	SyncFilmPictureContext(context.Background())
}

func SyncFilmPictureContext(ctx context.Context) {
	for ctx.Err() == nil {
		var ql []PictureQueue
		if err := db.Mdb.Order("id ASC").Limit(config.FilmScanSize).Find(&ql).Error; err != nil {
			log.Println("Find PictureQueue Failed: ", err)
			return
		}
		var doneIds []int64
		for _, q := range ql {
			if ctx.Err() != nil {
				break
			}
			doneIds = append(doneIds, q.Id)
			if ExistFileInfoByRid(q.Mid) {
				continue
			}
			fileName, err := util.SaveOnlineFile(q.Link, config.FilmPictureUploadDir)
			if err != nil {
				continue
			}
			SaveGallery(FileInfo{
				Link:        fmt.Sprint(config.FilmPictureAccess, fileName),
				Uid:         config.UserIdInitialVal,
				RelevanceId: q.Mid,
				Type:        0,
				Fid:         regexp.MustCompile(`\.[^.]+$`).ReplaceAllString(fileName, ""),
				FileType:    strings.TrimPrefix(filepath.Ext(fileName), "."),
			})
		}
		if len(doneIds) > 0 {
			if err := db.Mdb.Where("id IN ?", doneIds).Delete(&PictureQueue{}).Error; err != nil {
				log.Println("Delete PictureQueue Failed: ", err)
				return
			}
		}
		if len(ql) < config.FilmScanSize {
			return
		}
	}
}

func ReplaceDetailPic(d *MovieDetail) {
	masters := GetCollectSourceListByGrade(MasterCollect)
	if len(masters) <= 0 || !masters[0].SyncPictures {
		return
	}
	if !ExistFileInfoByRid(d.Mid) {
		return
	}
	f := GetFileInfoByRid(d.Mid)
	d.Picture = f.Link
}

func ReplaceBasicDetailPic(d *MovieBasicInfo) {
	if !ExistFileInfoByRid(d.Id) {
		return
	}
	f := GetFileInfoByRid(d.Id)
	d.Picture = f.Link
}

func replaceListPictures(movies []MovieDetail) {
	if len(movies) == 0 {
		return
	}
	masters := GetCollectSourceListByGrade(MasterCollect)
	if len(masters) == 0 || !masters[0].SyncPictures {
		return
	}
	mids := make([]int64, 0, len(movies))
	for _, m := range movies {
		mids = append(mids, m.Mid)
	}
	var files []FileInfo
	if err := db.Mdb.Select("relevance_id", "link").Where("relevance_id IN ?", mids).Order("id ASC").Find(&files).Error; err != nil {
		log.Println("Đọc hàng loạt ảnh bìa thất bại", err)
		return
	}
	links := make(map[int64]string, len(files))
	for _, f := range files {
		if _, ok := links[f.RelevanceId]; !ok {
			links[f.RelevanceId] = f.Link
		}
	}
	for i, m := range movies {
		if link, ok := links[m.Mid]; ok {
			movies[i].Picture = link
		}
	}
}
