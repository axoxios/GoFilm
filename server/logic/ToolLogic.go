package logic

import (
	"errors"
	"fmt"
	"server/model/system"
	"strings"
	"time"
	"unicode/utf8"
)


const (
	HitsToolMaxNames = 200
	HitsToolMaxValue = 1000000000
	hitsToolMaxNameLen = 100
)

type HitsToolRequest struct {
	Names   []string `json:"names"`
	Value   int64    `json:"value"`
	Mode    string   `json:"mode"`
	Refresh bool     `json:"refresh"`
}

type ToolLogic struct {
}

var TL = &ToolLogic{}

func (tl *ToolLogic) BatchFilmHits(req HitsToolRequest) ([]system.FilmHitsResult, error) {
	names, err := normalizeHitsNames(req.Names)
	if err != nil {
		return nil, err
	}
	if req.Value < 0 || req.Value > HitsToolMaxValue {
		return nil, fmt.Errorf("Giá trị độ phổ biến phải là số nguyên từ 0 đến %d", HitsToolMaxValue)
	}
	if req.Mode != "set" && req.Mode != "add" {
		return nil, errors.New("Tham số phương thức thao tác không hợp lệ")
	}
	return system.BatchUpdateFilmHits(names, req.Value, req.Mode == "add", req.Refresh, time.Now().Unix())
}

func normalizeHitsNames(names []string) ([]string, error) {
	list := make([]string, 0, len(names))
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		if utf8.RuneCountInString(name) > hitsToolMaxNameLen {
			return nil, fmt.Errorf("Tên phim không được vượt quá %d ký tự: %s", hitsToolMaxNameLen, name)
		}
		seen[name] = true
		list = append(list, name)
	}
	if len(list) == 0 {
		return nil, errors.New("Vui lòng điền ít nhất một tên phim")
	}
	if len(list) > HitsToolMaxNames {
		return nil, fmt.Errorf("Mỗi lần xử lý tối đa %d tên phim", HitsToolMaxNames)
	}
	return list, nil
}
