package logic

import (
	"errors"
	"server/model/system"
	"server/plugin/spider"
)

type SpiderLogic struct {
}

var SL *SpiderLogic

var errNoMaster = errors.New("Hiện chưa có trang thu thập chính nào được kích hoạt. Trang phụ chỉ thu thập địa chỉ phát, thông tin phim cần do trang chính thu thập và lưu vào hệ thống; vui lòng chỉnh sửa một nguồn, đặt «Mức ưu tiên trang» thành trang chính và kích hoạt")

func hasEnabledMaster() bool {
	for _, s := range system.GetCollectSourceListByGrade(system.MasterCollect) {
		if s.State {
			return true
		}
	}
	return false
}

func (sl *SpiderLogic) BatchCollect(time int, ids []string) error {
	if !hasEnabledMaster() {
		return errNoMaster
	}
	spider.BatchCollect(time, ids...)
	return nil
}

func (sl *SpiderLogic) StartCollect(id string, h int) error {
	fs := system.FindCollectSourceById(id)
	if fs == nil {
		return errors.New("Thông tin nguồn thu thập không tồn tại")
	}
	if !fs.State {
		return errors.New("Nguồn thu thập chưa được kích hoạt, vui lòng bật công tắc «Kích hoạt» trước")
	}
	if fs.Grade == system.SlaveCollect && !hasEnabledMaster() {
		return errNoMaster
	}
	return spider.StartCollectAsync(id, h)
}

func (sl *SpiderLogic) AutoCollect(time int) {
	go spider.AutoCollect(time)
}

func (sl *SpiderLogic) ClearFilms() {
	go spider.ClearSpider()
}

func (sl *SpiderLogic) ZeroCollect(time int) {
	go spider.StarZero(time)
}

func (sl *SpiderLogic) SyncCollect(ids string) {
	go spider.CollectSingleFilm(ids)
}

func (sl *SpiderLogic) CollectProgress() []spider.CollectProgress {
	return spider.GetProgressList()
}

func (sl *SpiderLogic) FilmClassCollect() error {
	l := system.GetCollectSourceListByGrade(system.MasterCollect)
	if l == nil {
		return errors.New("Không lấy được thông tin nguồn thu thập chính")
	}
	for _, fs := range l {
		if fs.State {
			return spider.CollectCategory(&fs)
		}
	}
	return errors.New("Không lấy được thông tin nguồn thu thập chính đang được kích hoạt")
}
