package logic

import (
	"errors"
	"fmt"
	"server/model/system"
	"server/plugin/common/conver"
	"time"
)


type FilmLogic struct {
}

var FL *FilmLogic


func (fl *FilmLogic) GetFilmPage(s system.SearchVo) []system.SearchInfo {
	sl := system.GetSearchPage(s)
	return sl
}

func (fl *FilmLogic) GetSearchOptions() map[string]any {
	var options = make(map[string]any)
	tree := system.GetCategoryTree()
	if tree.Category == nil {
		tree.Category = &system.Category{Id: 0, Name: "Tất cả danh mục", Show: true}
	}
	tree.Name = "Tất cả danh mục"
	options["class"] = conver.ConvertCategoryList(tree)
	options["remarks"] = []map[string]string{
		{"Name": "Tất cả", "Value": ""},
		{"Name": "Đã hoàn thành", "Value": system.RemarkFilterCompleted},
		{"Name": "Chưa hoàn thành", "Value": system.RemarkFilterOngoing},
	}
	var tagGroup = make(map[int64]map[string]any)
	for _, t := range tree.Children {
		option := system.GetSearchOptions(t.Id)
		if len(option) > 0 {
			tagGroup[t.Id] = system.GetSearchOptions(t.Id)
			if _, ok := options["year"]; !ok {
				options["year"] = tagGroup[t.Id]["Year"]
			}
		}

	}
	options["tags"] = tagGroup
	return options
}

func (fl *FilmLogic) SaveFilmDetail(fd system.FilmDetailVo) error {
	now := time.Now()
	fd.UpdateTime = now.Format(time.DateTime)
	fd.AddTime = fd.UpdateTime
	id := now.UnixMilli()
	for system.ExistMovieDetailByMid(id) || system.ExistSearchInfo(id) {
		id++
	}
	fd.Id = id
	detail, err := conver.CovertFilmDetailVo(fd)
	if err != nil || detail.PlayList == nil {
		return errors.New("Định dạng tham số phim không hợp lệ hoặc thiếu thông tin quan trọng")
	}

	return system.SaveDetail(detail)
}

func (fl *FilmLogic) DelFilm(id int64) error {
	s := system.GetSearchInfoById(id)
	if s == nil {
		return errors.New("Thông tin phim không tồn tại")
	}
	return system.DelFilmSearch(id)
}


func (fl *FilmLogic) GetFilmClassTree() system.CategoryTree {
	return system.GetCategoryTree()
}

func (fl *FilmLogic) GetFilmClassById(id int64) *system.CategoryTree {
	tree := system.GetCategoryTree()
	for _, c := range tree.Children {
		if c.Id == id {
			return c
		}
		if c.Children != nil {
			for _, subC := range c.Children {
				if subC.Id == id {
					return subC
				}
			}
		}
	}
	return nil
}

func (fl *FilmLogic) UpdateClass(class system.CategoryTree) error {
	tree := system.GetCategoryTree()
	for _, c := range tree.Children {
		if c.Id == class.Id {
			if class.Name != "" {
				c.Name = class.Name
			}
			c.Show = class.Show
			if err := system.SaveCategoryTree(&tree); err != nil {
				return fmt.Errorf("Cập nhật thông tin danh mục phim thất bại: %s", err.Error())
			}
			return nil
		}
		if c.Children != nil {
			for _, subC := range c.Children {
				if subC.Id == class.Id {
					if class.Name != "" {
						subC.Name = class.Name
					}
					if class.Show {
						if err := system.RecoverFilmSearch(class.Id); err != nil {
							return err
						}
					} else {
						if err := system.ShieldFilmSearch(class.Id); err != nil {
							return err
						}
					}
					subC.Show = class.Show
					if err := system.SaveCategoryTree(&tree); err != nil {
						return fmt.Errorf("Cập nhật thông tin danh mục phim thất bại: %s", err.Error())
					}
					return nil
				}
			}
		}
	}
	return errors.New("Thông tin danh mục cần cập nhật không tồn tại")
}

func (fl *FilmLogic) DelClass(id int64) error {
	tree := system.GetCategoryTree()
	for i, c := range tree.Children {
		if c.Id == id {
			tree.Children = append(tree.Children[:i], tree.Children[i+1:]...)
			if err := system.SaveCategoryTree(&tree); err != nil {
				return fmt.Errorf("Xóa thông tin danh mục phim thất bại: %s", err.Error())
			}
			return nil
		}
		if c.Children != nil {
			for j, subC := range c.Children {
				if subC.Id == id {
					c.Children = append(c.Children[:j], c.Children[j+1:]...)
					if err := system.SaveCategoryTree(&tree); err != nil {
						return fmt.Errorf("Xóa thông tin danh mục phim thất bại: %s", err.Error())
					}
					return nil
				}
			}
		}
	}
	return errors.New("Thông tin danh mục cần xóa không tồn tại")
}
