package logic

import (
	"errors"
	"server/model/system"
	"server/plugin/spider"
)

type CollectLogic struct {
}

var CollectL *CollectLogic


func (cl *CollectLogic) GetFilmSourceList() []system.FilmSource {
	return system.GetCollectSourceList()
}

func (cl *CollectLogic) GetFilmSource(id string) *system.FilmSource {
	return system.FindCollectSourceById(id)
}

func (cl *CollectLogic) UpdateFilmSource(s system.FilmSource) error {
	return system.UpdateCollectSource(s)
}

func (cl *CollectLogic) SaveFilmSource(s system.FilmSource) error {
	return system.AddCollectSource(s)
}

func (cl *CollectLogic) DelFilmSource(id string) error {
	s := system.FindCollectSourceById(id)
	if s == nil {
		return errors.New("Thông tin nguồn thu thập hiện tại không tồn tại, vui lòng không thao tác lại")
	}
	if s.Grade == system.MasterCollect {
		return errors.New("Không thể xóa trực tiếp trang chính, vui lòng chuyển thành trang phụ trước rồi mới xóa")
	}
	system.DelCollectResource(id)
	system.DelCategoryMapping(id)
	return nil
}


func (cl *CollectLogic) GetRecordList(params system.RecordRequestVo) []system.FailureRecord {
	return system.FailureRecordList(params)
}

func (cl *CollectLogic) GetRecordOptions() system.OptionGroup {
	var options = make(system.OptionGroup)
	options["collectType"] = []system.Option{{Name: "Tất cả", Value: -1}, {Name: "Chi tiết phim", Value: 0}, {Name: "Bài viết", Value: 1}, {Name: "Diễn viên", Value: 2}, {Name: "Nhân vật", Value: 3}, {Name: "Trang web", Value: 4}}
	options["status"] = []system.Option{{Name: "Tất cả", Value: -1}, {Name: "Chờ thử lại", Value: 1}, {Name: "Đã xử lý", Value: 0}}
	var originOptions = []system.Option{{Name: "Tất cả", Value: ""}}
	for _, v := range system.GetCollectSourceList() {
		originOptions = append(originOptions, system.Option{Name: v.Name, Value: v.Id})
	}
	options["origin"] = originOptions
	return options
}

func (cl *CollectLogic) CollectRecover(id int) error {
	fr := system.FindRecordById(uint(id))
	if fr == nil {
		return errors.New("Thu thập lại thất bại: không lấy được thông tin bản ghi thất bại")
	}
	go spider.SingleRecoverSpider(fr)

	return nil
}

func (cl *CollectLogic) RecoverAll() {

	go spider.FullRecoverSpider()
}

func (cl *CollectLogic) ClearDoneRecord() {
	system.DelDoneRecord()
}

func (cl *CollectLogic) ClearAllRecord() {
	system.TruncateRecordTable()
}
