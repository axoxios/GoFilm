package vi

import (
	"strings"
	"unicode"
)

// vietnameseFoldMap folds precomposed Vietnamese runes to ASCII lowercase equivalents
// using only the Go standard library (avoids pulling golang.org/x/text).
var vietnameseFoldMap = map[rune]rune{
	// a
	'à': 'a', 'á': 'a', 'ả': 'a', 'ã': 'a', 'ạ': 'a',
	'ă': 'a', 'ằ': 'a', 'ắ': 'a', 'ẳ': 'a', 'ẵ': 'a', 'ặ': 'a',
	'â': 'a', 'ầ': 'a', 'ấ': 'a', 'ẩ': 'a', 'ẫ': 'a', 'ậ': 'a',
	// d
	'đ': 'd',
	// e
	'è': 'e', 'é': 'e', 'ẻ': 'e', 'ẽ': 'e', 'ẹ': 'e',
	'ê': 'e', 'ề': 'e', 'ế': 'e', 'ể': 'e', 'ễ': 'e', 'ệ': 'e',
	// i
	'ì': 'i', 'í': 'i', 'ỉ': 'i', 'ĩ': 'i', 'ị': 'i',
	// o
	'ò': 'o', 'ó': 'o', 'ỏ': 'o', 'õ': 'o', 'ọ': 'o',
	'ô': 'o', 'ồ': 'o', 'ố': 'o', 'ổ': 'o', 'ỗ': 'o', 'ộ': 'o',
	'ơ': 'o', 'ờ': 'o', 'ớ': 'o', 'ở': 'o', 'ỡ': 'o', 'ợ': 'o',
	// u
	'ù': 'u', 'ú': 'u', 'ủ': 'u', 'ũ': 'u', 'ụ': 'u',
	'ư': 'u', 'ừ': 'u', 'ứ': 'u', 'ử': 'u', 'ữ': 'u', 'ự': 'u',
	// y
	'ỳ': 'y', 'ý': 'y', 'ỷ': 'y', 'ỹ': 'y', 'ỵ': 'y',
}

// FoldVietnamese lowercases text, strips Vietnamese diacritics (including combining marks),
// maps đ/Đ to d, and collapses repeated whitespace into single spaces.
func FoldVietnamese(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true // trim leading spaces
	for _, r := range strings.ToLower(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if mapped, ok := vietnameseFoldMap[r]; ok {
			r = mapped
		}
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
	}
	return strings.TrimRight(b.String(), " ")
}

func compactKey(s string) string {
	return strings.ReplaceAll(FoldVietnamese(s), " ", "")
}

// categoryAliases maps folded compact keys (zh-Hans, zh-Hant, en, vi variants)
// to canonical Vietnamese category names from the 4-group DefaultCategoryTree().
var categoryAliases = map[string]string{
	// === Top-level 4 groups ===
	"电影": "Phim điện ảnh", "電影": "Phim điện ảnh", "电影片": "Phim điện ảnh", "電影片": "Phim điện ảnh",
	"movie": "Phim điện ảnh", "movies": "Phim điện ảnh", "film": "Phim điện ảnh", "films": "Phim điện ảnh",
	"phimle": "Phim điện ảnh", "phimdienanh": "Phim điện ảnh",

	"电视剧": "Phim bộ", "電視劇": "Phim bộ", "连续剧": "Phim bộ", "連續劇": "Phim bộ", "剧集": "Phim bộ", "劇集": "Phim bộ",
	"tvseries": "Phim bộ", "series": "Phim bộ", "drama": "Phim bộ", "phimbo": "Phim bộ",

	"动漫": "Hoạt hình", "動漫": "Hoạt hình", "动漫片": "Hoạt hình", "动画": "Hoạt hình", "動畫": "Hoạt hình",
	"动画片": "Hoạt hình", "anime": "Hoạt hình", "animation": "Hoạt hình", "cartoon": "Hoạt hình", "hoathinh": "Hoạt hình",

	"短剧": "Phim ngắn", "短劇": "Phim ngắn", "短剧大全": "Phim ngắn", "微电影": "Phim ngắn", "短片": "Phim ngắn",
	"short": "Phim ngắn", "shorts": "Phim ngắn", "shortfilm": "Phim ngắn", "shortdrama": "Phim ngắn", "phimngan": "Phim ngắn",

	// === 1. Phim điện ảnh children ===
	"动作片": "Hành động", "動作片": "Hành động", "动作": "Hành động", "動作": "Hành động", "action": "Hành động", "hanhdong": "Hành động", "phimhanhdong": "Hành động",
	"喜剧片": "Hài hước", "喜劇片": "Hài hước", "喜剧": "Hài hước", "喜劇": "Hài hước", "comedy": "Hài hước", "hai": "Hài hước", "haihuoc": "Hài hước",
	"爱情片": "Tình cảm", "愛情片": "Tình cảm", "爱情": "Tình cảm", "愛情": "Tình cảm", "romance": "Tình cảm", "romantic": "Tình cảm", "tinhcam": "Tình cảm",
	"科幻片": "Khoa học viễn tưởng", "科幻": "Khoa học viễn tưởng", "scifi": "Khoa học viễn tưởng", "sci-fi": "Khoa học viễn tưởng", "sciencefiction": "Khoa học viễn tưởng", "khoahocvientuong": "Khoa học viễn tưởng", "vientuong": "Khoa học viễn tưởng",
	"恐怖片": "Kinh dị", "恐怖": "Kinh dị", "horror": "Kinh dị", "kinhdi": "Kinh dị",
	"剧情片": "Chính kịch", "劇情片": "Chính kịch", "剧情": "Chính kịch", "劇情": "Chính kịch", "chinhkich": "Chính kịch", "tamly": "Chính kịch",
	"悬疑片": "Bí ẩn", "懸疑片": "Bí ẩn", "悬疑": "Bí ẩn", "懸疑": "Bí ẩn", "mystery": "Bí ẩn", "bian": "Bí ẩn", "trinhtham": "Bí ẩn",
	"惊悚片": "Giật gân", "驚悚片": "Giật gân", "惊悚": "Giật gân", "驚悚": "Giật gân", "thriller": "Giật gân", "giatgan": "Giật gân",
	"犯罪片": "Hình sự", "犯罪": "Hình sự", "crime": "Hình sự", "detective": "Hình sự", "hinhsu": "Hình sự", "toipham": "Hình sự",
	"奇幻片": "Kỳ ảo", "奇幻": "Kỳ ảo", "魔幻": "Kỳ ảo", "fantasy": "Kỳ ảo", "kyao": "Kỳ ảo", "giatuong": "Kỳ ảo",
	"冒险片": "Phiêu lưu", "冒險片": "Phiêu lưu", "冒险": "Phiêu lưu", "冒險": "Phiêu lưu", "adventure": "Phiêu lưu", "phieuluu": "Phiêu lưu",
	"战争片": "Chiến tranh", "戰爭片": "Chiến tranh", "战争": "Chiến tranh", "戰爭": "Chiến tranh", "war": "Chiến tranh", "chientranh": "Chiến tranh",
	"历史片": "Lịch sử", "歷史片": "Lịch sử", "历史": "Lịch sử", "歷史": "Lịch sử", "history": "Lịch sử", "historical": "Lịch sử", "lichsu": "Lịch sử",
	"灾难片": "Thảm họa", "災難片": "Thảm họa", "灾难": "Thảm họa", "災難": "Thảm họa", "disaster": "Thảm họa", "thamhoa": "Thảm họa",
	"纪录片": "Tài liệu", "紀錄片": "Tài liệu", "记录片": "Tài liệu", "記錄片": "Tài liệu", "纪录": "Tài liệu", "记录": "Tài liệu", "documentary": "Tài liệu", "tailieu": "Tài liệu",
	"家庭片": "Gia đình", "家庭": "Gia đình", "family": "Gia đình", "giadinh": "Gia đình",
	"音乐片": "Âm nhạc", "音樂片": "Âm nhạc", "音乐": "Âm nhạc", "音樂": "Âm nhạc", "歌舞": "Âm nhạc", "music": "Âm nhạc", "musical": "Âm nhạc", "amnhac": "Âm nhạc",
	"西部片": "Viễn Tây", "西部": "Viễn Tây", "western": "Viễn Tây", "vientay": "Viễn Tây", "mientay": "Viễn Tây",
	"超级英雄": "Siêu anh hùng", "superhero": "Siêu anh hùng", "sieuanhhung": "Siêu anh hùng",
	"武侠": "Võ thuật - Kiếm hiệp", "武俠": "Võ thuật - Kiếm hiệp", "武打": "Võ thuật - Kiếm hiệp", "功夫": "Võ thuật - Kiếm hiệp", "wuxia": "Võ thuật - Kiếm hiệp", "martialarts": "Võ thuật - Kiếm hiệp", "vothuat": "Võ thuật - Kiếm hiệp", "kiemhiep": "Võ thuật - Kiếm hiệp", "vothuat-kiemhiep": "Võ thuật - Kiếm hiệp",
	"古装": "Cổ trang", "古裝": "Cổ trang", "古装片": "Cổ trang", "costume": "Cổ trang", "cotrang": "Cổ trang",
	"校园": "Học đường", "校園": "Học đường", "青春": "Học đường", "school": "Học đường", "hocduong": "Học đường",
	"体育": "Thể thao", "體育": "Thể thao", "sport": "Thể thao", "sports": "Thể thao", "thethao": "Thể thao",
	"传记": "Tiểu sử", "傳記": "Tiểu sử", "传记片": "Tiểu sử", "biography": "Tiểu sử", "biopic": "Tiểu sử", "tieusu": "Tiểu sử",
	"心理犯罪": "Tâm lý tội phạm", "tamlytoipham": "Tâm lý tội phạm",
	"生存": "Sinh tồn", "survival": "Sinh tồn", "sinhton": "Sinh tồn",
	"phimtruyenhinh": "Phim truyền hình", "tvmovie": "Phim truyền hình",
	"伦理片": "Tâm lý 18+", "倫理片": "Tâm lý 18+", "伦理": "Tâm lý 18+", "理论片": "Tâm lý 18+", "三级片": "Tâm lý 18+", "情色": "Tâm lý 18+", "erotic": "Tâm lý 18+", "adult": "Tâm lý 18+", "18+": "Tâm lý 18+", "tamly18+": "Tâm lý 18+",
	"院线": "Phim chiếu rạp", "院线电影": "Phim chiếu rạp", "theatrical": "Phim chiếu rạp", "phimchieurap": "Phim chiếu rạp",
	"独家": "Phim độc quyền", "獨播": "Phim độc quyền", "exclusive": "Phim độc quyền", "phimdocquyen": "Phim độc quyền",
	"配音": "Phim thuyết minh", "国语电影": "Phim thuyết minh", "dubbed": "Phim thuyết minh", "phimthuyetminh": "Phim thuyết minh",
	"电影解说": "Review phim", "電影解說": "Review phim", "解说": "Review phim", "影评": "Review phim", "review": "Review phim", "reviewphim": "Review phim",
	"预告片": "Trailer", "預告片": "Trailer", "预告": "Trailer", "trailer": "Trailer", "trailers": "Trailer", "teaser": "Trailer",
	"4k": "Phim 4K", "4k电影": "Phim 4K", "4k片": "Phim 4K", "uhd": "Phim 4K", "2160p": "Phim 4K", "phim4k": "Phim 4K",
	"phimlekhac": "Phim lẻ khác",

	// === 2. Phim bộ children ===
	"国产剧": "Phim Trung Quốc", "國產劇": "Phim Trung Quốc", "大陆剧": "Phim Trung Quốc", "内地剧": "Phim Trung Quốc", "中国剧": "Phim Trung Quốc", "phimtrungquoc": "Phim Trung Quốc",
	"香港剧": "Phim Hồng Kông", "港剧": "Phim Hồng Kông", "港劇": "Phim Hồng Kông", "phimhongkong": "Phim Hồng Kông",
	"台湾剧": "Phim Đài Loan", "台灣劇": "Phim Đài Loan", "台剧": "Phim Đài Loan", "台劇": "Phim Đài Loan", "phimdailoan": "Phim Đài Loan",
	"韩国剧": "Phim Hàn Quốc", "韓國劇": "Phim Hàn Quốc", "韩剧": "Phim Hàn Quốc", "韓劇": "Phim Hàn Quốc", "kdrama": "Phim Hàn Quốc", "phimhanquoc": "Phim Hàn Quốc",
	"日本剧": "Phim Nhật Bản", "日剧": "Phim Nhật Bản", "日劇": "Phim Nhật Bản", "jdrama": "Phim Nhật Bản", "phimnhatban": "Phim Nhật Bản",
	"欧美剧": "Phim Âu Mỹ", "歐美劇": "Phim Âu Mỹ", "美剧": "Phim Âu Mỹ", "美劇": "Phim Âu Mỹ", "英剧": "Phim Âu Mỹ", "phimaumy": "Phim Âu Mỹ",
	"越南剧": "Phim Việt Nam", "越剧": "Phim Việt Nam", "phimvietnam": "Phim Việt Nam",
	"泰国剧": "Phim Thái Lan", "泰剧": "Phim Thái Lan", "泰劇": "Phim Thái Lan", "phimthailan": "Phim Thái Lan",
	"印度剧": "Phim Ấn Độ", "印剧": "Phim Ấn Độ", "phimando": "Phim Ấn Độ",
	"菲律宾剧": "Phim Philippines", "phimphilippines": "Phim Philippines",
	"新加坡剧": "Phim Singapore", "phimsingapore": "Phim Singapore",
	"西班牙剧": "Phim Tây Ban Nha", "phimtaybannha": "Phim Tây Ban Nha",
	"宫斗": "Phim cung đấu", "宮鬥": "Phim cung đấu", "宫斗剧": "Phim cung đấu", "phimcungdau": "Phim cung đấu",
	"玄幻": "Phim huyền huyễn", "仙侠": "Phim huyền huyễn", "仙俠": "Phim huyền huyễn", "xianxia": "Phim huyền huyễn", "phimhuyenhuyen": "Phim huyền huyễn",
	"lgbt": "Phim LGBT", "bl": "Phim LGBT", "gl": "Phim LGBT", "耽美": "Phim LGBT", "phimlgbt": "Phim LGBT",
	"phimtailieu": "Phim tài liệu",
	"phimbokhac": "Phim bộ khác", "海外剧": "Phim bộ khác",

	// === 3. Hoạt hình children ===
	"国产动漫": "Hoạt hình Trung Quốc", "國產動漫": "Hoạt hình Trung Quốc", "国漫": "Hoạt hình Trung Quốc", "donghua": "Hoạt hình Trung Quốc", "hoathinhtrungquoc": "Hoạt hình Trung Quốc",
	"日本动漫": "Hoạt hình Nhật Bản", "日韩动漫": "Hoạt hình Nhật Bản", "日漫": "Hoạt hình Nhật Bản", "hoathinhnhatban": "Hoạt hình Nhật Bản",
	"欧美动漫": "Hoạt hình Âu Mỹ", "歐美動漫": "Hoạt hình Âu Mỹ", "hoathinhaumy": "Hoạt hình Âu Mỹ",
	"韩国动漫": "Hoạt hình Hàn Quốc", "韩漫": "Hoạt hình Hàn Quốc", "hoathinhhanquoc": "Hoạt hình Hàn Quốc",
	"越南动漫": "Hoạt hình Việt Nam", "hoathinhvietnam": "Hoạt hình Việt Nam",
	"少儿": "Hoạt hình thiếu nhi", "儿童": "Hoạt hình thiếu nhi", "kids": "Hoạt hình thiếu nhi", "hoathinhthieunhi": "Hoạt hình thiếu nhi",
	"里番动漫": "Hoạt hình người lớn", "里番": "Hoạt hình người lớn", "成人动漫": "Hoạt hình người lớn", "hoathinhnguoilon": "Hoạt hình người lớn",
	"3d动漫": "Hoạt hình 3D", "3d动画": "Hoạt hình 3D", "hoathinh3d": "Hoạt hình 3D",
	"ai动漫": "Hoạt hình AI", "ai动画": "Hoạt hình AI", "ai漫剧": "Hoạt hình AI", "hoathinhai": "Hoạt hình AI",
	"动画电影": "Phim hoạt hình chiếu rạp", "動畫電影": "Phim hoạt hình chiếu rạp", "剧场版": "Phim hoạt hình chiếu rạp", "phimhoathinhchieurap": "Phim hoạt hình chiếu rạp",
	"动态漫画": "Truyện tranh động", "動態漫畫": "Truyện tranh động", "漫改": "Truyện tranh động", "truyentranhdong": "Truyện tranh động",
	"海外动漫": "Hoạt hình khác", "hoathinhkhac": "Hoạt hình khác",

	// === 4. Phim ngắn children ===
	"古装仙侠": "Phim ngắn cổ trang tiên hiệp", "phimngancotrangtienhiep": "Phim ngắn cổ trang tiên hiệp",
	"穿越": "Phim ngắn xuyên không", "xuyenkhong": "Phim ngắn xuyên không", "phimnganxuyenkhong": "Phim ngắn xuyên không",
	"重生": "Phim ngắn trọng sinh", "trongsinh": "Phim ngắn trọng sinh", "phimngantrongsinh": "Phim ngắn trọng sinh",
	"系统": "Phim ngắn hệ thống", "hethong": "Phim ngắn hệ thống", "phimnganhethong": "Phim ngắn hệ thống",
	"脑洞悬疑": "Phim ngắn bí ẩn kỳ ảo", "phimnganbiankyao": "Phim ngắn bí ẩn kỳ ảo",
	"现代都市": "Phim ngắn đô thị", "現代都市": "Phim ngắn đô thị", "都市": "Phim ngắn đô thị", "dothi": "Phim ngắn đô thị", "phimngandothi": "Phim ngắn đô thị",
	"总裁": "Phim ngắn tổng tài", "霸总": "Phim ngắn tổng tài", "tongtai": "Phim ngắn tổng tài", "phimngantongtai": "Phim ngắn tổng tài",
	"女频恋爱": "Phim ngắn ngôn tình", "女頻戀愛": "Phim ngắn ngôn tình", "女频": "Phim ngắn ngôn tình", "甜宠": "Phim ngắn ngôn tình", "ngontinh": "Phim ngắn ngôn tình", "phimnganngontinh": "Phim ngắn ngôn tình",
	"反转爽剧": "Phim ngắn báo thù - Vả mặt", "反轉爽劇": "Phim ngắn báo thù - Vả mặt", "爽文": "Phim ngắn báo thù - Vả mặt", "逆袭": "Phim ngắn báo thù - Vả mặt", "战神": "Phim ngắn báo thù - Vả mặt", "phimnganbaothu-vamat": "Phim ngắn báo thù - Vả mặt",
	"phimngandrama": "Phim ngắn drama",
	"phimnganhaihuoc": "Phim ngắn hài hước",
	"phimngankinhdi": "Phim ngắn kinh dị",
	"phimngangiadinh": "Phim ngắn gia đình",
	"phimngangoicam": "Phim ngắn gợi cảm",
	"ai短剧": "Phim ngắn khác", "phimngankhac": "Phim ngắn khác",

	// Generic "other" (refined by NormalizeCategoryWithParent when parent group is known)
	"其他": "Khác", "其它": "Khác", "other": "Khác", "others": "Khác", "khac": "Khác",
}

// areaAliases maps regions/countries to canonical Vietnamese names.
var areaAliases = map[string]string{
	"越南": "Việt Nam", "vietnam": "Việt Nam", "vn": "Việt Nam",
	"中国": "Trung Quốc", "中國": "Trung Quốc", "中国大陆": "Trung Quốc", "中國大陸": "Trung Quốc", "大陆": "Trung Quốc", "内地": "Trung Quốc", "china": "Trung Quốc", "trungquoc": "Trung Quốc",
	"韩国": "Hàn Quốc", "韓國": "Hàn Quốc", "korea": "Hàn Quốc", "southkorea": "Hàn Quốc", "hanquoc": "Hàn Quốc",
	"日本": "Nhật Bản", "japan": "Nhật Bản", "nhatban": "Nhật Bản",
	"欧美": "Âu Mỹ", "歐美": "Âu Mỹ", "美国": "Âu Mỹ", "美國": "Âu Mỹ", "英国": "Âu Mỹ", "英國": "Âu Mỹ", "法国": "Âu Mỹ", "法國": "Âu Mỹ", "德国": "Âu Mỹ", "德國": "Âu Mỹ", "加拿大": "Âu Mỹ", "澳大利亚": "Âu Mỹ", "usa": "Âu Mỹ", "us": "Âu Mỹ", "uk": "Âu Mỹ", "aumy": "Âu Mỹ",
	"香港": "Hồng Kông", "中国香港": "Hồng Kông", "hongkong": "Hồng Kông", "hk": "Hồng Kông",
	"台湾": "Đài Loan", "台灣": "Đài Loan", "臺灣": "Đài Loan", "中国台湾": "Đài Loan", "taiwan": "Đài Loan", "dailoan": "Đài Loan",
	"泰国": "Thái Lan", "泰國": "Thái Lan", "thailand": "Thái Lan", "thailan": "Thái Lan",
	"印度": "Ấn Độ", "india": "Ấn Độ", "ando": "Ấn Độ",
	"菲律宾": "Philippines", "菲律賓": "Philippines", "philippines": "Philippines",
	"新加坡": "Singapore", "singapore": "Singapore",
	"西班牙": "Tây Ban Nha", "spain": "Tây Ban Nha", "taybannha": "Tây Ban Nha",
	"马来西亚": "Malaysia", "馬來西亞": "Malaysia", "malaysia": "Malaysia",
	"其他": "Khác", "其它": "Khác", "other": "Khác", "khac": "Khác",
}

// languageAliases maps languages to canonical Vietnamese names.
var languageAliases = map[string]string{
	"越南语": "Tiếng Việt", "越南語": "Tiếng Việt", "vietnamese": "Tiếng Việt", "tiengviet": "Tiếng Việt", "vietsub": "Vietsub",
	"国语": "Tiếng Trung", "國語": "Tiếng Trung", "汉语": "Tiếng Trung", "漢語": "Tiếng Trung", "普通话": "Tiếng Trung", "中文": "Tiếng Trung", "mandarin": "Tiếng Trung", "chinese": "Tiếng Trung", "tiengtrung": "Tiếng Trung",
	"粤语": "Tiếng Quảng Đông", "粵語": "Tiếng Quảng Đông", "cantonese": "Tiếng Quảng Đông", "tiengquangdong": "Tiếng Quảng Đông",
	"英语": "Tiếng Anh", "英語": "Tiếng Anh", "english": "Tiếng Anh", "tienganh": "Tiếng Anh",
	"韩语": "Tiếng Hàn", "韓語": "Tiếng Hàn", "korean": "Tiếng Hàn", "tienghan": "Tiếng Hàn",
	"日语": "Tiếng Nhật", "日語": "Tiếng Nhật", "japanese": "Tiếng Nhật", "tiengnhat": "Tiếng Nhật",
	"泰语": "Tiếng Thái", "泰語": "Tiếng Thái", "thai": "Tiếng Thái", "tiengthai": "Tiếng Thái",
	"法语": "Tiếng Pháp", "法語": "Tiếng Pháp", "french": "Tiếng Pháp", "tiengphap": "Tiếng Pháp",
	"德语": "Tiếng Đức", "德語": "Tiếng Đức", "german": "Tiếng Đức", "tiengduc": "Tiếng Đức",
	"西班牙语": "Tiếng Tây Ban Nha", "spanish": "Tiếng Tây Ban Nha",
	"印地语": "Tiếng Hindi", "hindi": "Tiếng Hindi", "tienghindi": "Tiếng Hindi",
	"闽南语": "Tiếng Mân Nam", "閩南語": "Tiếng Mân Nam",
	"其他": "Khác", "其它": "Khác", "other": "Khác", "khac": "Khác",
}

// groupOtherFallback maps a canonical parent group name to its specific "other" child.
var groupOtherFallback = map[string]string{
	"Phim điện ảnh": "Phim lẻ khác",
	"Phim bộ":       "Phim bộ khác",
	"Hoạt hình":     "Hoạt hình khác",
	"Phim ngắn":     "Phim ngắn khác",
}

// shortDramaChildByKey overrides generic genre terms when they appear under "Phim ngắn".
var shortDramaChildByKey = map[string]string{
	"古装": "Phim ngắn cổ trang tiên hiệp", "古裝": "Phim ngắn cổ trang tiên hiệp", "仙侠": "Phim ngắn cổ trang tiên hiệp", "cotrang": "Phim ngắn cổ trang tiên hiệp",
	"喜剧": "Phim ngắn hài hước", "喜劇": "Phim ngắn hài hước", "haihuoc": "Phim ngắn hài hước", "hai": "Phim ngắn hài hước",
	"恐怖": "Phim ngắn kinh dị", "kinhdi": "Phim ngắn kinh dị",
	"家庭": "Phim ngắn gia đình", "giadinh": "Phim ngắn gia đình",
	"剧情": "Phim ngắn drama", "drama": "Phim ngắn drama",
	"伦理": "Phim ngắn gợi cảm", "情色": "Phim ngắn gợi cảm", "goicam": "Phim ngắn gợi cảm",
}

// NormalizeCategory maps a category name (zh/en/vi) to its canonical Vietnamese name.
// Returns (rawTrimmed, false) when no static mapping matches.
func NormalizeCategory(name string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", false
	}
	k := compactKey(trimmed)
	if v, ok := categoryAliases[k]; ok {
		return v, true
	}
	for _, suf := range []string{"片", "剧", "劇", "频道", "頻道", "大全"} {
		if strings.HasSuffix(k, suf) {
			if v, ok := categoryAliases[strings.TrimSuffix(k, suf)]; ok {
				return v, true
			}
		}
	}
	return trimmed, false
}

// NormalizeCategoryWithParent resolves context-dependent child names using the parent group.
// Examples: ("其他", "Phim bộ") -> ("Phim bộ khác", true), ("恐怖", "Phim ngắn") -> ("Phim ngắn kinh dị", true).
func NormalizeCategoryWithParent(name, parentName string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", false
	}
	parentCanon, hasParent := NormalizeCategory(parentName)
	k := compactKey(trimmed)

	if hasParent && parentCanon == "Phim ngắn" {
		if v, ok := shortDramaChildByKey[k]; ok {
			return v, true
		}
	}
	if canon, ok := NormalizeCategory(trimmed); ok {
		if canon == "Khác" && hasParent {
			if fb, exists := groupOtherFallback[parentCanon]; exists {
				return fb, true
			}
		}
		return canon, true
	}
	return trimmed, false
}

// NormalizeArea maps a country/region tag (zh/en/vi) to its canonical Vietnamese name.
func NormalizeArea(name string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", false
	}
	if v, ok := areaAliases[compactKey(trimmed)]; ok {
		return v, true
	}
	return trimmed, false
}

// NormalizeLanguage maps a language tag (zh/en/vi) to its canonical Vietnamese name.
func NormalizeLanguage(name string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", false
	}
	if v, ok := languageAliases[compactKey(trimmed)]; ok {
		return v, true
	}
	return trimmed, false
}

// NormalizePlot normalizes a single genre/plot tag using categoryAliases.
func NormalizePlot(name string) (string, bool) {
	return NormalizeCategory(name)
}

// NormalizeClassTags normalizes a comma-separated ClassTag string (deduplicating canonical hits).
func NormalizeClassTags(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, ",")
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		token := strings.TrimSpace(p)
		if token == "" {
			continue
		}
		if norm, ok := NormalizePlot(token); ok {
			token = norm
		}
		k := compactKey(token)
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, token)
	}
	return strings.Join(out, ",")
}

// CategoryKey returns a stable comparison key for matching categories across languages.
func CategoryKey(name string) string {
	if canonical, ok := NormalizeCategory(name); ok {
		return compactKey(canonical)
	}
	k := compactKey(name)
	k = strings.TrimSuffix(k, "片")
	k = strings.TrimSuffix(k, "剧")
	k = strings.TrimSuffix(k, "劇")
	return k
}
