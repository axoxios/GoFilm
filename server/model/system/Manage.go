package system

import (
	"encoding/json"
	"log"
	"server/config"
	"sort"
)

type BasicConfig struct {
	SiteName string `json:"siteName"`
	Domain   string `json:"domain"`
	Logo     string `json:"logo"`
	Keyword  string `json:"keyword"`
	Describe string `json:"describe"`
	Notice   string `json:"notice"`
	State    bool   `json:"state"`
	Hint     string `json:"hint"`
	PlayerURL string `json:"playerUrl"`
	TurnstileSiteKey string `json:"turnstileSiteKey"`
	TurnstileSecretKey string `json:"turnstileSecretKey"`
}

func (c BasicConfig) CaptchaEnabled() bool {
	return c.TurnstileSiteKey != "" && c.TurnstileSecretKey != ""
}

type Banner struct {
	Id      string `json:"id"`
	Mid     int64  `json:"mid,string"`
	Name    string `json:"name"`
	Year    int64  `json:"year"`
	CName   string `json:"cName"`
	Poster  string `json:"poster"`
	Picture string `json:"picture"`
	Remark  string `json:"remark"`
	Sort    int64  `json:"sort"`
}

type Banners []Banner

func (bl Banners) Len() int {
	return len(bl)
}
func (bl Banners) Less(i, j int) bool {
	return bl[i].Sort < bl[j].Sort
}
func (bl Banners) Swap(i, j int) {
	bl[i], bl[j] = bl[j], bl[i]
}


func SaveSiteBasic(c BasicConfig) error {
	data, _ := json.Marshal(c)
	return KVSet(config.SiteConfigBasic, string(data), config.ManageConfigExpired)
}

func GetSiteBasic() BasicConfig {
	c := BasicConfig{}
	data := KVGet(config.SiteConfigBasic)
	if len(data) <= 0 {
		return c
	}
	if err := json.Unmarshal([]byte(data), &c); err != nil {
		log.Println("GetSiteBasic Err", err)
	}
	return c
}

func GetBanners() Banners {
	var bl Banners
	data := KVGet(config.BannersKey)
	if len(data) <= 0 {
		return bl
	}
	if err := json.Unmarshal([]byte(data), &bl); err != nil {
		log.Println("Get Banners Error", err)
	}
	sort.Sort(bl)
	return bl
}

func SaveBanners(bl Banners) error {
	data, err := marshalStoredBanners(bl)
	if err != nil {
		return err
	}
	return KVSet(config.BannersKey, string(data), config.ManageConfigExpired)
}
