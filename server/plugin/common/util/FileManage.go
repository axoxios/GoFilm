package util

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"server/config"
)


func SaveOnlineFile(url, dir string) (path string, err error) {
	r := &RequestInfo{Uri: url}
	ApiGet(r)
	if len(r.Resp) <= 0 {
		err = errors.New("SyncPicture Failed: response is empty")
		return
	}
	if _, err = os.Stat(dir); os.IsNotExist(err) {
		err = os.MkdirAll(dir, os.ModePerm)
		if err != nil {
			return
		}
	}
	fileName := filepath.Join(dir, filepath.Base(url))
	file, err := os.Create(fileName)
	if err != nil {
		return
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	_, err = writer.Write(r.Resp)
	err = writer.Flush()
	return filepath.Base(fileName), err

}

func CreateBaseDir() error {
	if _, err := os.Stat(config.FilmPictureUploadDir); os.IsNotExist(err) {
		return os.MkdirAll(config.FilmPictureUploadDir, os.ModePerm)
	}
	return nil
}

func RemoveFile(path string) error {
	err := os.Remove(path)
	return err
}
