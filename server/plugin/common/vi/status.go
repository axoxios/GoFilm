package vi

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	reUpdateToEp   = regexp.MustCompile(`(?i)(?:更新至|更至|updated\s*to|cập\s*nhật\s*(?:đến|tới)?)\s*第?\s*(\d+)\s*(?:集|话|話|期|ep|eps|episode|tập)?$`)
	reFullEp       = regexp.MustCompile(`(?i)^(?:全|共|complete|full|trọn\s*bộ)\s*(\d+)\s*(?:集|话|話|期|ep|eps|episode|tập)?$`)
	reSingleEp     = regexp.MustCompile(`(?i)^(?:第\s*(\d+)\s*(?:集|话|話|期)|(?:ep|episode)\s*\.?\s*(\d+)|tập\s*(\d+))$`)
	reMultiPartSep = regexp.MustCompile(`\s*[/|,;]+\s*`)
	reQualityTag   = regexp.MustCompile(`(?i)^(hd|fhd|uhd|4k|2k|1080p|720p|480p|bd|bluray|cam|hdcam|ts|hdts|tc|hdtc|hc|web-dl|webdl|rip)$`)
)

var exactRemarks = map[string]string{
	"已完结": "Hoàn thành", "完结": "Hoàn thành", "全集": "Trọn bộ", "全": "Trọn bộ",
	"已完成": "Hoàn thành", "已完": "Hoàn thành", "完結": "Hoàn thành",
	"completed": "Hoàn thành", "complete": "Hoàn thành", "finished": "Hoàn thành", "end": "Hoàn thành",
	"full": "Full", "hoanthanh": "Hoàn thành", "hoantat": "Hoàn thành", "tronbo": "Trọn bộ",
	"连载中": "Đang cập nhật", "連載中": "Đang cập nhật", "更新中": "Đang cập nhật",
	"ongoing": "Đang cập nhật", "updating": "Đang cập nhật", "dangcapnhat": "Đang cập nhật",
	"预告": "Trailer", "预告片": "Trailer", "預告": "Trailer", "trailer": "Trailer", "teaser": "Trailer",
	"正片": "Full", "高清": "HD", "超清": "Full HD", "蓝光": "BluRay", "藍光": "BluRay", "标清": "SD",
	"抢先版": "CAM", "槍版": "CAM", "枪版": "CAM", "tc版": "TC", "ts版": "TS",
	"国语": "Lồng tiếng Trung", "粤语": "Tiếng Quảng Đông", "中字": "Phụ đề Trung", "中英双字": "Phụ đề song ngữ",
	"vietsub": "Vietsub", "thuyetminh": "Thuyết minh", "longtieng": "Lồng tiếng",
}

// NormalizeRemarks normalizes finite status/episode/quality remark patterns into Vietnamese.
// Unmatched free-form strings are preserved verbatim to avoid corrupting unknown values.
func NormalizeRemarks(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parts := reMultiPartSep.Split(trimmed, -1)
	if len(parts) > 1 {
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			norm := normalizeSingleRemark(p)
			if norm != "" {
				out = append(out, norm)
			}
		}
		if len(out) == 0 {
			return ""
		}
		return strings.Join(out, " / ")
	}
	return normalizeSingleRemark(trimmed)
}

func normalizeSingleRemark(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return ""
	}
	if v, ok := exactRemarks[compactKey(trimmed)]; ok {
		return v
	}
	if m := reUpdateToEp.FindStringSubmatch(trimmed); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return fmt.Sprintf("Tập %d", n)
		}
		return trimmed
	}
	if m := reFullEp.FindStringSubmatch(trimmed); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return fmt.Sprintf("Trọn bộ %d tập", n)
		}
		return trimmed
	}
	if m := reSingleEp.FindStringSubmatch(trimmed); len(m) == 4 {
		num := m[1]
		if num == "" {
			num = m[2]
		}
		if num == "" {
			num = m[3]
		}
		if n, err := strconv.Atoi(num); err == nil && n > 0 {
			return fmt.Sprintf("Tập %d", n)
		}
		return trimmed
	}
	if reQualityTag.MatchString(trimmed) {
		up := strings.ToUpper(trimmed)
		if up == "FHD" {
			return "Full HD"
		}
		return up
	}
	return trimmed
}
