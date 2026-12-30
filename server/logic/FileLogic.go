package logic

import (
	"fmt"
	"path/filepath"
	"server/config"
	"server/model/system"
	"server/plugin/common/util"
	"strings"
)

type FileLogic struct {
}

var FileL FileLogic

func (fl *FileLogic) SingleFileUpload(fileName string, uid int) string {
	var f = system.FileInfo{Link: fmt.Sprint(config.FilmPictureAccess, filepath.Base(fileName)), Uid: uid, Type: 0}
	f.Fid = strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
	f.FileType = strings.TrimPrefix(filepath.Ext(fileName), ".")
	system.SaveGallery(f)
	return f.Link
}

func (fl *FileLogic) GetPhotoPage(page *system.Page) []system.FileInfo {
	var tl = []string{"jpeg", "jpg", "png", "webp"}
	return system.GetFileInfoPage(tl, page)
}

func (fl *FileLogic) RemoveFileById(id uint) error {
	f := system.GetFileInfoById(id)
	err := util.RemoveFile(f.StoragePath())
	if err != nil {
		return err
	}
	system.DelFileInfo(id)
	return err
}
