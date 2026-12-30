package system

import (
	"encoding/json"
	"strconv"
	"strings"
)

func UnmarshalMovieIDs(data []byte, target any, names ...string) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for key, raw := range fields {
		for _, name := range names {
			if !strings.EqualFold(key, name) || len(raw) == 0 {
				continue
			}
			if raw[0] == '-' || (raw[0] >= '0' && raw[0] <= '9') {
				fields[key], _ = json.Marshal(string(raw))
			}
			break
		}
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return json.Unmarshal(normalized, target)
}

func (v *FilmDetailVo) UnmarshalJSON(data []byte) error {
	type plain FilmDetailVo
	return UnmarshalMovieIDs(data, (*plain)(v), "id")
}

func (v *Banner) UnmarshalJSON(data []byte) error {
	type plain Banner
	return UnmarshalMovieIDs(data, (*plain)(v), "mid")
}

func (v TopicVo) MarshalJSON() ([]byte, error) {
	type plain TopicVo
	var mids []string
	if v.Mids != nil {
		mids = make([]string, len(v.Mids))
		for i, mid := range v.Mids {
			mids[i] = strconv.FormatInt(mid, 10)
		}
	}
	return json.Marshal(struct {
		*plain
		Mids []string `json:"mids"`
	}{plain: (*plain)(&v), Mids: mids})
}

func marshalStoredBanners(bl Banners) ([]byte, error) {
	type plain Banner
	type storedBanner struct {
		*plain
		Mid int64 `json:"mid"`
	}
	var stored []storedBanner
	if bl != nil {
		stored = make([]storedBanner, len(bl))
		for i := range bl {
			stored[i] = storedBanner{plain: (*plain)(&bl[i]), Mid: bl[i].Mid}
		}
	}
	return json.Marshal(stored)
}
