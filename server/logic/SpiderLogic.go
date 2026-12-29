package logic

import (
	"errors"
	"server/model/system"
	"server/plugin/spider"
)

type SpiderLogic struct {
}

var SL *SpiderLogic

// 附属站点只保存播放地址, 影片本身的信息来自采集主站, 没有启用的主站时附属站点采集不会产生任何可展示的影片
var errNoMaster = errors.New("Hiện chưa có trang thu thập chính nào được kích hoạt. Trang phụ chỉ thu thập địa chỉ phát, thông tin phim cần do trang chính thu thập và lưu vào hệ thống; vui lòng chỉnh sửa một nguồn, đặt «Mức ưu tiên trang» thành trang chính và kích hoạt")

// hasEnabledMaster 是否存在已启用的采集主站
func hasEnabledMaster() bool {
	for _, s := range system.GetCollectSourceListByGrade(system.MasterCollect) {
		if s.State {
			return true
		}
	}
	return false
}

// BatchCollect 批量采集
func (sl *SpiderLogic) BatchCollect(time int, ids []string) error {
	if !hasEnabledMaster() {
		return errNoMaster
	}
	spider.BatchCollect(time, ids...)
	return nil
}

// StartCollect 执行对指定站点的采集任务
func (sl *SpiderLogic) StartCollect(id string, h int) error {
	// 先判断采集站是否存在于系统数据中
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

// AutoCollect 自动采集
func (sl *SpiderLogic) AutoCollect(time int) {
	go spider.AutoCollect(time)
}

// ClearFilms 删除采集的数据信息
func (sl *SpiderLogic) ClearFilms() {
	go spider.ClearSpider()
}

// ZeroCollect 数据清除从零开始采集
func (sl *SpiderLogic) ZeroCollect(time int) {
	go spider.StarZero(time)
}

// SyncCollect 同步采集
func (sl *SpiderLogic) SyncCollect(ids string) {
	go spider.CollectSingleFilm(ids)
}

// CollectProgress 获取采集任务进度列表
func (sl *SpiderLogic) CollectProgress() []spider.CollectProgress {
	return spider.GetProgressList()
}

// FilmClassCollect 影视分类采集, 直接覆盖当前分类数据
func (sl *SpiderLogic) FilmClassCollect() error {
	l := system.GetCollectSourceListByGrade(system.MasterCollect)
	if l == nil {
		return errors.New("Không lấy được thông tin nguồn thu thập chính")
	}
	// 获取主站点信息, 只取第一条有效
	for _, fs := range l {
		if fs.State {
			// 同步执行, 让失败原因直接返回给前端
			return spider.CollectCategory(&fs)
		}
	}
	return errors.New("Không lấy được thông tin nguồn thu thập chính đang được kích hoạt")
}
