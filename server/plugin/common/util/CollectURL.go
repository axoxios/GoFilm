package util

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

const JuliangAPIURL = "https://api.juliang.live/api/provide/vod/from/jlplayer/at/json/"

// IsJuliangAPI 按域名识别巨量接口, 不按可任意修改的采集站备注识别。
func IsJuliangAPI(uri string) bool {
	u, err := url.Parse(uri)
	return err == nil && strings.EqualFold(u.Hostname(), "api.juliang.live")
}

// BuildRequestURL 保留完整接口 URL 中的查询参数，本次参数覆盖同名参数，nil 值明确删除该参数。
func BuildRequestURL(uri string, params url.Values) (string, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return "", err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("Địa chỉ giao diện thu thập phải là URL HTTP(S) đầy đủ")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", fmt.Errorf("Tham số truy vấn của giao diện thu thập không hợp lệ: %w", err)
	}
	for k, v := range params {
		if v == nil {
			q.Del(k)
		} else {
			q[k] = append([]string(nil), v...)
		}
	}
	if IsJuliangAPI(uri) {
		if h := q.Get("h"); h != "" {
			n, err := strconv.Atoi(h)
			if err != nil || n < 1 || n > 168 {
				return "", fmt.Errorf("Thời lượng thu thập Juliang h phải từ 1 đến 168 giờ")
			}
		}
		if ids := q.Get("ids"); ids != "" && len(strings.Split(ids, ",")) > 50 {
			return "", fmt.Errorf("Mỗi yêu cầu Juliang có tối đa 50 ids")
		}
		if limit := q.Get("limit"); limit != "" {
			n, err := strconv.Atoi(limit)
			if err != nil || n < 1 || n > 100 {
				return "", fmt.Errorf("limit phân trang Juliang phải từ 1 đến 100")
			}
		} else {
			q.Set("limit", "100")
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}
