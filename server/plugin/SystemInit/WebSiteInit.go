package SystemInit

import (
	"server/model/system"
	"server/plugin/common/util"
)

// SiteConfigInit 网站配置初始化
func SiteConfigInit() {

}

// BasicConfigInit 初始化网站基本配置信息
func BasicConfigInit() {
	var bc = system.BasicConfig{
		SiteName: "GoFilm",
		Domain:   "http://127.0.0.1:3600",
		Logo:     "https://s2.loli.net/2023/12/05/O2SEiUcMx5aWlv4.jpg",
		Keyword:  "Xem phim trực tuyến, xem phim miễn phí",
		Describe: "Trang xem phim trực tuyến, thu thập tự động, tích hợp nhiều nguồn phát",
		Notice:   "Nếu bị giật, hãy thử tải lại trang  ·  Tài nguyên trên trang được thu thập từ internet, chỉ dùng cho mục đích học tập và trao đổi",
		State:    true,
		Hint:     "Trang đang nâng cấp, tạm thời không truy cập được !!!",
		// 留空表示使用内置的巨量解析入口
		PlayerURL: "",
	}
	_ = system.SaveSiteBasic(bc)
}

func BannersInit() {
	var bl = system.Banners{
		system.Banner{Id: util.GenerateSalt(), Name: "Cô gái thú cưng ở Sakurasou", Year: 2020, CName: "Anime Nhật - Hàn", Poster: "https://pic1.imgdb.cn/item/69e441783c746ca9770a03ce.jpg", Picture: "https://img.bfzypic.com/upload/vod/20230424-43/06e79232a4650aea00f7476356a49847.jpg", Remark: "Trọn bộ"},
		system.Banner{Id: util.GenerateSalt(), Name: "Re:Zero – Bắt đầu lại ở thế giới khác", Year: 2020, CName: "Anime Nhật - Hàn", Poster: "https://pic1.imgdb.cn/item/69e441793c746ca9770a03d1.jpg", Picture: "https://img.bfzypic.com/upload/vod/20230424-43/06e79232a4650aea00f7476356a49847.jpg", Remark: "Trọn bộ"},
		system.Banner{Id: util.GenerateSalt(), Name: "Nhà có năm nàng dâu", Year: 2020, CName: "Anime Nhật - Hàn", Poster: "https://pic1.imgdb.cn/item/69e441793c746ca9770a03d0.jpg", Picture: "https://img.bfzypic.com/upload/vod/20230424-43/06e79232a4650aea00f7476356a49847.jpg", Remark: "Trọn bộ"},
		system.Banner{Id: util.GenerateSalt(), Name: "Chuyện tình thanh xuân bi hài của tôi quả nhiên là sai lầm", Year: 2020, CName: "Anime Nhật - Hàn", Poster: "https://pic1.imgdb.cn/item/69e441793c746ca9770a03cf.jpg", Picture: "https://img.bfzypic.com/upload/vod/20230424-43/06e79232a4650aea00f7476356a49847.jpg", Remark: "Trọn bộ"},
	}
	_ = system.SaveBanners(bl)
}
