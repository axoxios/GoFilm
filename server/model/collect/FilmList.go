package collect

import (
	"encoding/xml"
)



type CommonPage struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	Page      any    `json:"page"`
	PageCount int    `json:"pagecount"`
	Limit     any    `json:"limit"`
	Total     int    `json:"total"`
}

type FilmListPage struct {
	Code      int         `json:"code"`
	Msg       string      `json:"msg"`
	Page      any         `json:"page"`
	PageCount int         `json:"pagecount"`
	Limit     any         `json:"limit"`
	Total     int         `json:"total"`
	List      []FilmList  `json:"list"`
	Class     []FilmClass `json:"class"`
}

type FilmList struct {
	VodID       int64  `json:"vod_id"`
	VodName     string `json:"vod_name"`
	TypeID      int64  `json:"type_id"`
	TypeName    string `json:"type_name"`
	VodEn       string `json:"vod_en"`
	VodTime     string `json:"vod_time"`
	VodRemarks  string `json:"vod_remarks"`
	VodPlayFrom string `json:"vod_play_from"`
}

type FilmClass struct {
	TypeID   int64  `json:"type_id"`
	TypePid  int64  `json:"type_pid"`
	TypeName string `json:"type_name"`
}


type RssL struct {
	XMLName xml.Name      `xml:"rss"`
	Version string        `xml:"version,attr"`
	List    FilmListPageX `xml:"list"`
	ClassXL ClassXL       `xml:"class"`
}
type FilmListPageX struct {
	XMLName     xml.Name    `xml:"list"`
	Page        string      `xml:"page,attr"`
	PageCount   int         `xml:"pagecount,attr"`
	PageSize    string      `xml:"pagesize,attr"`
	RecordCount int         `xml:"recordcount,attr"`
	Videos      []VideoList `xml:"video"`
}

type VideoList struct {
	Last string `xml:"last"`
	ID   int64  `xml:"id"`
	Tid  int64  `xml:"tid"`
	Name CDATA  `xml:"name"`
	Type string `xml:"type"`
	Dt   string `xml:"dt"`
	Note CDATA  `xml:"note"`
}

type ClassXL struct {
	XMLName xml.Name `xml:"class"`
	ClassX  []ClassX `xml:"ty"`
}

type ClassX struct {
	XMLName xml.Name `xml:"ty"`
	ID      int64    `xml:"id,attr"`
	Pid     int64    `xml:"pid,attr"`
	Value   string   `xml:",chardata"`
}

