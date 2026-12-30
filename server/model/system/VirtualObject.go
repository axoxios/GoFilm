package system

import "time"

type SearchTagsVO struct {
	Pid      int64  `json:"pid"`
	Cid      int64  `json:"cid"`
	Plot     string `json:"plot"`
	Area     string `json:"area"`
	Language string `json:"language"`
	Year     int64  `json:"year"`
	Sort     string `json:"sort"`
}

type FilmCronVo struct {
	Ids    []string `json:"ids"`
	Time   int      `json:"time"`
	Spec   string   `json:"spec"`
	Model  int      `json:"model"`
	State  bool     `json:"state"`
	Remark string   `json:"remark"`
}

type CronTaskVo struct {
	FilmCollectTask
	PreV string `json:"preV"`
	Next string `json:"next"`
}

type FilmTaskOptions struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Option struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}
type OptionGroup map[string][]Option

type CollectParams struct {
	Id    string   `json:"id"`
	Ids   []string `json:"ids"`
	Time  int      `json:"time"`
	Batch bool     `json:"batch"`
}

type SearchVo struct {
	Name     string `json:"name"`
	Pid      int64  `json:"pid"`
	Cid      int64  `json:"cid"`
	Plot     string `json:"plot"`
	Area     string `json:"area"`
	Language string `json:"language"`
	Year     int64  `json:"year"`
	Remarks   string `json:"remarks"`
	BeginTime int64  `json:"beginTime"`
	EndTime   int64  `json:"endTime"`
	Paging    *Page  `json:"paging"`
}

type FilmDetailVo struct {
	Id           int64    `json:"id,string"`
	Cid          int64    `json:"cid"`
	Pid          int64    `json:"pid"`
	Name         string   `json:"name"`
	Picture      string   `json:"picture"`
	PlayFrom     []string `json:"playFrom"`
	DownFrom     string   `json:"DownFrom"`
	PlayLink     string   `json:"playLink"`
	DownloadLink string   `json:"downloadLink"`
	SubTitle     string   `json:"subTitle"`
	CName        string   `json:"cName"`
	EnName       string   `json:"enName"`
	Initial      string   `json:"initial"`
	ClassTag     string   `json:"classTag"`
	Actor        string   `json:"actor"`
	Director     string   `json:"director"`
	Writer       string   `json:"writer"`
	Remarks      string   `json:"remarks"`
	ReleaseDate  string   `json:"releaseDate"`
	Area         string   `json:"area"`
	Language     string   `json:"language"`
	Year         string   `json:"year"`
	State        string   `json:"state"`
	UpdateTime   string   `json:"updateTime"`
	AddTime      string   `json:"addTime"`
	DbId         int64    `json:"dbId"`
	DbScore      string   `json:"dbScore"`
	Hits         int64    `json:"hits"`
	Content      string   `json:"content"`
}

type UserInfoVo struct {
	Id        uint      `json:"id"`
	UserName  string    `json:"userName"`
	Email     string    `json:"email"`
	Gender    int       `json:"gender"`
	NickName  string    `json:"nickName"`
	Avatar    string    `json:"avatar"`
	Status    int       `json:"status"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

type PlayLinkVo struct {
	Id       string     `json:"id"`
	Name     string     `json:"name"`
	PlayFrom string     `json:"playFrom"`
	LinkList []PlayItem `json:"linkList"`
}

type MovieDetailVo struct {
	Id          int64        `json:"id,string" gorm:"primaryKey"`
	Mid         int64        `json:"mid,string"`
	Cid         int64        `json:"cid"`
	Pid         int64        `json:"pid"`
	Name        string       `json:"name"`
	Picture     string       `json:"picture"`
	SubTitle    string       `json:"subTitle"`
	CName       string       `json:"cName"`
	EnName      string       `json:"enName"`
	Initial     string       `json:"initial"`
	ClassTag    string       `json:"classTag"`
	Actor       string       `json:"actor"`
	Director    string       `json:"director"`
	Writer      string       `json:"writer"`
	Blurb       string       `json:"blurb"`
	Remarks     string       `json:"remarks"`
	ReleaseDate string       `json:"releaseDate"`
	Area        string       `json:"area"`
	Language    string       `json:"language"`
	Year        string       `json:"year"`
	State       string       `json:"state"`
	UpdateTime  string       `json:"updateTime"`
	AddTime     int64        `json:"addTime"`
	DbId        int64        `json:"dbId"`
	DbScore     string       `json:"dbScore"`
	Hits        int64        `json:"hits"`
	Content     string       `json:"content"`
	PlayFrom    FromList     `json:"playFrom" gorm:"type:text"`
	DownFrom    string       `json:"DownFrom"`
	List        []PlayLinkVo `json:"list"`
	DownloadList MoviePlayList `json:"downloadList" gorm:"type:text"`
}

type RecordRequestVo struct {
	OriginId    string    `json:"originId"`
	CollectType int       `json:"collectType"`
	Hour        int       `json:"hour"`
	Status      int       `json:"status"`
	BeginTime   time.Time `json:"beginTime"`
	EndTime     time.Time `json:"endTime"`
	Paging      *Page     `json:"paging"`
}


func ConvertMovieDetailVo(d MovieDetail, l []PlayLinkVo) MovieDetailVo {
	return MovieDetailVo{
		Id:          d.Id,
		Mid:         d.Mid,
		Cid:         d.Cid,
		Pid:         d.Pid,
		Name:        d.Name,
		Picture:     d.Picture,
		SubTitle:    d.SubTitle,
		CName:       d.CName,
		EnName:      d.EnName,
		Initial:     d.Initial,
		ClassTag:    d.ClassTag,
		Actor:       d.Actor,
		Director:    d.Director,
		Writer:      d.Writer,
		Blurb:       "",
		Remarks:     d.Remarks,
		ReleaseDate: d.ReleaseDate,
		Area:        d.Area,
		Language:    d.Language,
		Year:        d.Year,
		State:       d.State,
		UpdateTime:  d.UpdateTime,
		AddTime:     d.AddTime,
		DbId:        d.DbId,
		DbScore:     d.DbScore,
		Hits:        d.Hits,
		Content:     d.Content,
		PlayFrom:    d.PlayFrom,
		DownFrom:    d.DownFrom,
		List:        l,
	}
}
