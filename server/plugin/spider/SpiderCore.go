package spider

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"server/model/collect"
	"server/model/system"
	"server/plugin/common/conver"
	"server/plugin/common/util"
)

type FilmCollect interface {
	GetClassList(r util.RequestInfo) ([]collect.FilmClass, error)
	GetCategoryTree(r util.RequestInfo) (*system.CategoryTree, error)
	GetPageCount(r util.RequestInfo) (count int, err error)
	GetFilmDetail(r util.RequestInfo) (list []system.MovieDetail, err error)
}

func respEmptyError(r util.RequestInfo) error {
	if len(r.Err) > 0 {
		return errors.New(r.Err)
	}
	return errors.New("Nội dung nguồn thu thập trả về trống")
}

type JsonCollect struct {
}

func (jc *JsonCollect) GetClassList(r util.RequestInfo) ([]collect.FilmClass, error) {
	r = util.CopyRequestInfo(r)
	r.Params.Set(`ac`, "list")
	r.Params.Set(`pg`, "1")
	util.ApiGet(&r)
	if len(r.Resp) <= 0 {
		log.Println("filmListPage lấy dữ liệu bất thường : Resp Is Empty")
		return nil, respEmptyError(r)
	}
	filmListPage := collect.FilmListPage{}
	if err := json.Unmarshal(r.Resp, &filmListPage); err != nil {
		return nil, errors.New("Phân tích dữ liệu danh mục thất bại: " + err.Error())
	}
	if filmListPage.Code != 1 {
		return nil, fmt.Errorf("Yêu cầu danh mục tới nguồn thu thập thất bại: %s", filmListPage.Msg)
	}
	if len(filmListPage.Class) == 0 {
		return nil, errors.New("Nguồn thu thập không trả về thông tin danh mục")
	}
	return filmListPage.Class, nil
}

func (jc *JsonCollect) GetCategoryTree(r util.RequestInfo) (*system.CategoryTree, error) {
	cl, err := jc.GetClassList(r)
	if err != nil {
		return nil, err
	}
	return conver.GenCategoryTree(cl), nil
}

func (jc *JsonCollect) GetPageCount(r util.RequestInfo) (count int, err error) {
	r = util.CopyRequestInfo(r)
	r.Params.Set("ac", "detail")
	r.Params.Set("pg", "1")
	util.ApiGet(&r)
	if len(r.Resp) <= 0 {
		err = respEmptyError(r)
		return
	}
	res := collect.CommonPage{}
	err = json.Unmarshal(r.Resp, &res)
	if err != nil {
		return
	}
	if res.Code != 1 {
		return 0, fmt.Errorf("Yêu cầu phân trang tới nguồn thu thập thất bại: %s", res.Msg)
	}
	if res.PageCount < 0 {
		return 0, errors.New("Nguồn thu thập trả về số trang không hợp lệ")
	}
	count = int(res.PageCount)
	return
}

func (jc *JsonCollect) GetFilmDetail(r util.RequestInfo) (list []system.MovieDetail, err error) {
	r = util.CopyRequestInfo(r)
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("Chuyển đổi chi tiết phim thất bại: %v", e)
			log.Println("GetMovieDetail Failed : ", e)
		}
	}()
	r.Params.Set(`ac`, `detail`)
	util.ApiGet(&r)
	var detailPage collect.FilmDetailLPage
	//details := system.DetailListInfo{}
	if len(r.Resp) <= 0 {
		err = respEmptyError(r)
		return
	}
	if err = json.Unmarshal(r.Resp, &detailPage); err != nil {
		return
	}
	if detailPage.Code != 1 {
		return nil, fmt.Errorf("Yêu cầu chi tiết tới nguồn thu thập thất bại: %s", detailPage.Msg)
	}
	//mc := system.GetCollectSourceListByGrade(system.MasterCollect)[0]
	//if mc.Uri == r.Uri {
	//	collect.BatchSaveOriginalDetail(detailPage.List)
	//}

	list = conver.ConvertFilmDetails(detailPage.List)
	return
}

func (jc *JsonCollect) CustomSearch(r util.RequestInfo) {
	if len(r.Params.Get("ac")) <= 0 {
		r.Params.Set("ac", "detail")
	}
	r.Params.Set("pg", "1")
}

func (jc *JsonCollect) GetSingleFilm(r util.RequestInfo, ids string) {
	r.Params.Set("ac", "detail")
	r.Params.Set("pg", "1")
	r.Params.Set("ids", ids)
}

func (jc *JsonCollect) FailureRecord(r util.RequestInfo) {
	// Ghi lại các tham số thu thập khi quá trình thu thập thất bại

	// 1. Thông tin nguồn thu thập (ID)

	// 2. Tham số thu thập, h phim mới nhất trong x giờ, pg số trang

	// 3. Thông tin lỗi được ghi vào bảng failure_records bởi system.SaveFailureRecord

}

func (jc *JsonCollect) FilmDetailRetry(r util.RequestInfo) {

}

type XmlCollect struct {
}
