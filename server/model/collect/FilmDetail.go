package collect

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)



type FilmDetailLPage struct {
	Code      int          `json:"code"`
	Msg       string       `json:"msg"`
	Page      any          `json:"page"`
	PageCount int          `json:"pagecount"`
	Limit     any          `json:"limit"`
	Total     int          `json:"total"`
	List      []FilmDetail `json:"list"`
}

type FilmDetail struct {
	VodID            int64  `json:"vod_id"`
	TypeID           int64  `json:"type_id"`
	TypeID1          int64  `json:"type_id_1"`
	GroupID          int    `json:"group_id"`
	VodName          string `json:"vod_name"`
	VodSub           string `json:"vod_sub"`
	VodEn            string `json:"vod_en"`
	VodStatus        int64  `json:"vod_status"`
	VodLetter        string `json:"vod_letter"`
	VodColor         string `json:"vod_color"`
	VodTag           string `json:"vod_tag"`
	VodClass         string `json:"vod_class"`
	VodPic           string `json:"vod_pic"`
	VodPicThumb      string `json:"vod_pic_thumb"`
	VodPicSlide      string `json:"vod_pic_slide"`
	VodPicScreenshot string `json:"vod_pic_screenshot"`
	VodActor         string `json:"vod_actor"`
	VodDirector      string `json:"vod_director"`
	VodWriter        string `json:"vod_writer"`
	VodBehind        string `json:"vod_behind"`
	VodBlurb         string `json:"vod_blurb"`
	VodRemarks       string `json:"vod_remarks"`
	VodPubDate       string `json:"vod_pubdate"`
	VodTotal         int64  `json:"vod_total"`
	VodSerial        string `json:"vod_serial"`
	VodTv            string `json:"vod_tv"`
	VodWeekday       string `json:"vod_weekday"`
	VodArea          string `json:"vod_area"`
	VodLang          string `json:"vod_lang"`
	VodYear          string `json:"vod_year"`
	VodVersion       string `json:"vod_version"`
	VodState         string `json:"vod_state"`
	VodAuthor        string `json:"vod_author"`
	VodJumpUrl       string `json:"vod_jumpurl"`
	VodTpl           string `json:"vod_tpl"`
	VodTplPlay       string `json:"vod_tpl_play"`
	VodTplDown       string `json:"vod_tpl_down"`
	VodIsEnd         int64  `json:"vod_isend"`
	VodLock          int64  `json:"vod_lock"`
	VodLevel         int64  `json:"vod_level"`
	VodCopyright     int64  `json:"vod_copyright"`
	VodPoints        int64  `json:"vod_points"`
	VodPointsPlay    int64  `json:"vod_points_play"`
	VodPointsDown    int64  `json:"vod_points_down"`
	VodHits          int64  `json:"vod_hits"`
	VodHitsDay       int64  `json:"vod_hits_day"`
	VodHitsWeek      int64  `json:"vod_hits_week"`
	VodHitsMonth     int64  `json:"vod_hits_month"`
	VodDuration      string `json:"vod_duration"`
	VodUp            int64  `json:"vod_up"`
	VodDown          int64  `json:"vod_down"`
	VodScore         string `json:"vod_score"`
	VodScoreAll      int64  `json:"vod_score_all"`
	VodScoreNum      int64  `json:"vod_score_num"`
	VodTime          string `json:"vod_time"`
	VodTimeAdd       int64  `json:"vod_time_add"`
	VodTimeHits      int64  `json:"vod_time_hits"`
	VodTimeMake      int64  `json:"vod_time_make"`
	VodTrySee        int64  `json:"vod_trysee"`
	VodDouBanID      int64  `json:"vod_douban_id"`
	VodDouBanScore   string `json:"vod_douban_score"`
	VodReRrl         string `json:"vod_reurl"`
	VodRelVod        string `json:"vod_rel_vod"`
	VodRelArt        string `json:"vod_rel_art"`
	VodPwd           string `json:"vod_pwd"`
	VodPwdURL        string `json:"vod_pwd_url"`
	VodPwdPlay       string `json:"vod_pwd_play"`
	VodPwdPlayURL    string `json:"vod_pwd_play_url"`
	VodPwdDown       string `json:"vod_pwd_down"`
	VodPwdDownURL    string `json:"vod_pwd_down_url"`
	VodContent       string `json:"vod_content"`
	VodPlayFrom      string `json:"vod_play_from"`
	VodPlayServer    string `json:"vod_play_server"`
	VodPlayNote      string `json:"vod_play_note"`
	VodPlayURL       string `json:"vod_play_url"`
	VodDownFrom      string `json:"vod_down_from"`
	VodDownServer    string `json:"vod_down_server"`
	VodDownNote      string `json:"vod_down_note"`
	VodDownURL       string `json:"vod_down_url"`
	VodPlot          int64  `json:"vod_plot"`
	VodPlotName      string `json:"vod_plot_name"`
	VodPlotDetail    string `json:"vod_plot_detail"`
	TypeName         string `json:"type_name"`
}

func (fd *FilmDetail) UnmarshalJSON(data []byte) error {
	type plain FilmDetail
	var v struct {
		*plain
		Serial   json.RawMessage `json:"vod_serial"`
		ScoreNum json.RawMessage `json:"vod_score_num"`
	}
	v.plain = (*plain)(fd)
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	fd.VodScoreNum = 0
	if len(v.ScoreNum) > 0 && string(v.ScoreNum) != "null" {
		if v.ScoreNum[0] == '"' {
			var value string
			if err := json.Unmarshal(v.ScoreNum, &value); err != nil {
				return err
			}
			if value = strings.TrimSpace(value); value != "" {
				n, err := strconv.ParseInt(value, 10, 64)
				if err != nil {
					return fmt.Errorf("Không phân tích được vod_score_num: %w", err)
				}
				fd.VodScoreNum = n
			}
		} else if err := json.Unmarshal(v.ScoreNum, &fd.VodScoreNum); err != nil {
			return fmt.Errorf("Không phân tích được vod_score_num: %w", err)
		}
	}
	fd.VodSerial = ""
	if len(v.Serial) == 0 || string(v.Serial) == "null" {
		return nil
	}
	if v.Serial[0] == '"' {
		return json.Unmarshal(v.Serial, &fd.VodSerial)
	}
	var n json.Number
	if err := json.Unmarshal(v.Serial, &n); err != nil {
		return err
	}
	fd.VodSerial = n.String()
	return nil
}


type RssD struct {
	XMLName xml.Name        `xml:"rss"`
	Version string          `xml:"version,attr"`
	List    FilmDetailPageX `xml:"list"`
}

type CDATA struct {
	Text string `xml:",cdata"`
}

func (c *CDATA) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	return d.DecodeElement(&c.Text, &start)
}

type FilmDetailPageX struct {
	XMLName     xml.Name      `xml:"list"`
	Page        string        `xml:"page,attr"`
	PageCount   int           `xml:"pagecount,attr"`
	PageSize    string        `xml:"pagesize,attr"`
	RecordCount int           `xml:"recordcount,attr"`
	Videos      []VideoDetail `xml:"video"`
}
type VideoDetail struct {
	XMLName  xml.Name `xml:"video"`
	Last     string   `xml:"last"`
	ID       int64    `xml:"id"`
	Tid      int64    `xml:"tid"`
	Name     CDATA    `xml:"name"`
	Type     string   `xml:"type"`
	Pic      string   `xml:"pic"`
	Lang     string   `xml:"lang"`
	Area     string   `xml:"area"`
	Year     string   `xml:"year"`
	PubDate  string   `xml:"pubdate"`
	DoubanID int64    `xml:"douban_id"`
	Score    string   `xml:"douban_score"`
	State    string   `xml:"state"`
	Note     CDATA    `xml:"note"`
	Actor    CDATA    `xml:"actor"`
	Director CDATA    `xml:"director"`
	DL       DL       `xml:"dl"`
	Des      CDATA    `xml:"des"`
}

type DL struct {
	XMLName xml.Name `xml:"dl"`
	DD      []DD     `xml:"dd"`
}

type DD struct {
	XMLName xml.Name `xml:"dd"`
	Flag    string   `xml:"flag,attr"`
	Value   string   `xml:",cdata"`
}

func (dd *DD) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var value struct {
		Flag string `xml:"flag,attr"`
		Text string `xml:",chardata"`
	}
	if err := d.DecodeElement(&value, &start); err != nil {
		return err
	}
	dd.XMLName, dd.Flag, dd.Value = start.Name, value.Flag, value.Text
	return nil
}

