package logic

import (
	"errors"
	"fmt"
	"server/model/system"
	"server/plugin/common/conver"
	"server/plugin/spider"
)


type CategoryRuleVo struct {
	system.CategoryRule
	AutoId int64 `json:"autoId"`
	Leaf   bool  `json:"leaf"`
	New    bool  `json:"new"`
}

type LocalCategoryVo struct {
	Id    int64  `json:"id"`
	Pid   int64  `json:"pid"`
	Name  string `json:"name"`
	Label string `json:"label"`
	Show  bool   `json:"show"`
}

type CategoryMappingVo struct {
	SourceId  string             `json:"sourceId"`
	Grade     system.SourceGrade `json:"grade"`
	Saved     bool               `json:"saved"`
	UpdatedAt int64              `json:"updatedAt"`
	Warning   string             `json:"warning"`
	Remote    []CategoryRuleVo   `json:"remote"`
	Local     []LocalCategoryVo  `json:"local"`
}

func (cl *CollectLogic) GetCategoryMapping(id string) (*CategoryMappingVo, error) {
	s := system.FindCollectSourceById(id)
	if s == nil {
		return nil, errors.New("Thông tin nguồn thu thập không tồn tại")
	}
	vo := &CategoryMappingVo{SourceId: s.Id, Grade: s.Grade, Remote: []CategoryRuleVo{}, Local: localCategoryOptions()}
	saved := system.GetCategoryMapping(s.Id)
	savedRules := map[int64]system.CategoryRule{}
	if saved != nil {
		vo.Saved, vo.UpdatedAt = true, saved.UpdatedAt
		for _, r := range saved.Rules {
			savedRules[r.RemoteId] = r
		}
	}

	var rules []system.CategoryRule
	classes, err := spider.GetRemoteClassList(s)
	switch {
	case err == nil:
		for _, c := range classes {
			r := system.CategoryRule{RemoteId: c.TypeID, RemotePid: c.TypePid, RemoteName: c.TypeName}
			if old, ok := savedRules[c.TypeID]; ok {
				r.LocalId, r.Skip = old.LocalId, old.Skip
			}
			rules = append(rules, r)
		}
	case saved != nil:
		rules = saved.Rules
		vo.Warning = "Lấy danh mục nguồn thu thập thất bại, đang hiển thị ánh xạ đã lưu lần trước: " + err.Error()
	default:
		return nil, fmt.Errorf("Lấy danh mục nguồn thu thập thất bại: %w", err)
	}

	matcher := system.NewCategoryMatcher()
	names, hasChild := map[int64]string{}, map[int64]bool{}
	for _, r := range rules {
		names[r.RemoteId] = r.RemoteName
		if r.RemotePid != r.RemoteId {
			hasChild[r.RemotePid] = true
		}
	}
	for _, r := range rules {
		item := CategoryRuleVo{CategoryRule: r, Leaf: !hasChild[r.RemoteId]}
		if c := matcher.Match(r.RemoteName, names[r.RemotePid]); c != nil {
			item.AutoId = c.Id
		}
		_, known := savedRules[r.RemoteId]
		item.New = saved != nil && !known
		vo.Remote = append(vo.Remote, item)
	}
	return vo, nil
}

func (cl *CollectLogic) SaveCategoryMapping(id string, rules []system.CategoryRule) error {
	if system.FindCollectSourceById(id) == nil {
		return errors.New("Thông tin nguồn thu thập không tồn tại")
	}
	if len(rules) == 0 {
		return errors.New("Ánh xạ danh mục không được để trống")
	}
	matcher := system.NewCategoryMatcher()
	seen := map[int64]bool{}
	for _, r := range rules {
		if seen[r.RemoteId] {
			return fmt.Errorf("Danh mục nguồn thu thập «%s» bị trùng", r.RemoteName)
		}
		seen[r.RemoteId] = true
		if r.LocalId > 0 && matcher.Find(r.LocalId) == nil {
			return fmt.Errorf("Danh mục của trang tương ứng với danh mục nguồn thu thập «%s» không tồn tại, vui lòng chọn lại", r.RemoteName)
		}
	}
	if err := system.SaveCategoryMapping(system.CategoryMapping{SourceId: id, Rules: rules}); err != nil {
		return fmt.Errorf("Lưu ánh xạ danh mục thất bại: %w", err)
	}
	return nil
}

func (cl *CollectLogic) InitLocalCategory(id string) error {
	s := system.FindCollectSourceById(id)
	if s == nil {
		return errors.New("Thông tin nguồn thu thập không tồn tại")
	}
	if !system.NewCategoryMatcher().Empty() {
		return errors.New("Trang đã có danh mục phim, vui lòng cấu hình ánh xạ trực tiếp; nếu cần điều chỉnh danh mục của trang, hãy vào mục «Danh mục phim»")
	}
	classes, err := spider.GetRemoteClassList(s)
	if err != nil {
		return fmt.Errorf("Lấy danh mục nguồn thu thập thất bại: %w", err)
	}
	return system.SaveCategoryTree(conver.GenCategoryTree(classes))
}

func localCategoryOptions() []LocalCategoryVo {
	list := []LocalCategoryVo{}
	for _, t := range system.GetCategoryTree().Children {
		if t.Category == nil {
			continue
		}
		list = append(list, LocalCategoryVo{Id: t.Id, Pid: t.Pid, Name: t.Name, Label: t.Name, Show: t.Show})
		for _, c := range t.Children {
			if c.Category == nil {
				continue
			}
			list = append(list, LocalCategoryVo{Id: c.Id, Pid: c.Pid, Name: c.Name, Label: t.Name + " / " + c.Name, Show: t.Show && c.Show})
		}
	}
	return list
}
