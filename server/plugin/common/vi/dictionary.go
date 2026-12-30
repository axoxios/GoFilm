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
// to canonical Vietnamese category names from DefaultCategoryTree().
var categoryAliases = map[string]string{
	// Top-level groups
	"dinhdang": "Định dạng", "format": "Định dạng", "formats": "Định dạng",
	"theloai&chude": "Thể loại & Chủ đề", "theloaichude": "Thể loại & Chủ đề", "genre": "Thể loại & Chủ đề", "genres": "Thể loại & Chủ đề", "theloai": "Thể loại & Chủ đề",
	"quocgia": "Quốc gia", "region": "Quốc gia", "regions": "Quốc gia", "country": "Quốc gia", "khuvuc": "Quốc gia",
	"nhankythuat&dactinh": "Nhãn kỹ thuật & Đặc tính", "nhankythuat": "Nhãn kỹ thuật & Đặc tính", "metabadges": "Nhãn kỹ thuật & Đặc tính",

	// 1. Format
	"电影": "Phim điện ảnh", "電影": "Phim điện ảnh", "电影片": "Phim điện ảnh", "電影片": "Phim điện ảnh",
	"movie": "Phim điện ảnh", "movies": "Phim điện ảnh", "film": "Phim điện ảnh", "films": "Phim điện ảnh", "phimle": "Phim điện ảnh", "phimdienanh": "Phim điện ảnh",
	"电视剧": "Phim truyền hình", "電視劇": "Phim truyền hình", "连续剧": "Phim truyền hình", "連續劇": "Phim truyền hình", "剧集": "Phim truyền hình", "劇集": "Phim truyền hình",
	"tvseries": "Phim truyền hình", "tv": "Phim truyền hình", "series": "Phim truyền hình", "drama": "Phim truyền hình", "phimbo": "Phim truyền hình", "phimtruyenhinh": "Phim truyền hình",
	"短剧": "Phim ngắn", "短劇": "Phim ngắn", "短剧大全": "Phim ngắn", "微电影": "Phim ngắn", "短片": "Phim ngắn",
	"short": "Phim ngắn", "shorts": "Phim ngắn", "shortfilm": "Phim ngắn", "shortdrama": "Phim ngắn", "phimngan": "Phim ngắn",
	"动漫": "Hoạt hình", "動漫": "Hoạt hình", "动漫片": "Hoạt hình", "动画": "Hoạt hình", "動畫": "Hoạt hình", "动画片": "Hoạt hình", "动画电影": "Hoạt hình", "国产动漫": "Hoạt hình", "日韩动漫": "Hoạt hình", "欧美动漫": "Hoạt hình", "港台动漫": "Hoạt hình", "海外动漫": "Hoạt hình", "里番动漫": "Hoạt hình",
	"anime": "Hoạt hình", "animation": "Hoạt hình", "cartoon": "Hoạt hình", "hoathinh": "Hoạt hình",
	"综艺": "Chương trình giải trí", "綜藝": "Chương trình giải trí", "综艺片": "Chương trình giải trí", "大陆综艺": "Chương trình giải trí", "日韩综艺": "Chương trình giải trí", "港台综艺": "Chương trình giải trí", "欧美综艺": "Chương trình giải trí", "真人秀": "Chương trình giải trí",
	"variety": "Chương trình giải trí", "varietyshow": "Chương trình giải trí", "tvshow": "Chương trình giải trí", "show": "Chương trình giải trí", "chuongtrinhgiaitri": "Chương trình giải trí",
	"体育": "Thể thao", "體育": "Thể thao", "体育赛事": "Thể thao", "體育賽事": "Thể thao",
	"sport": "Thể thao", "sports": "Thể thao", "thethao": "Thể thao",
	"预告片": "Trailer", "預告片": "Trailer", "预告": "Trailer", "trailer": "Trailer", "trailers": "Trailer", "teaser": "Trailer",
	"电影解说": "Review / Phân tích", "電影解說": "Review / Phân tích", "解说": "Review / Phân tích", "影评": "Review / Phân tích",
	"review": "Review / Phân tích", "analysis": "Review / Phân tích", "review/phantich": "Review / Phân tích", "reviewphantich": "Review / Phân tích",

	// 2. Genre & Topic - Hành động & Phiêu lưu
	"动作片": "Hành động", "動作片": "Hành động", "动作": "Hành động", "動作": "Hành động", "action": "Hành động", "hanhdong": "Hành động", "phimhanhdong": "Hành động",
	"冒险片": "Phiêu lưu", "冒險片": "Phiêu lưu", "冒险": "Phiêu lưu", "冒險": "Phiêu lưu", "adventure": "Phiêu lưu", "phieuluu": "Phiêu lưu",
	"战争片": "Chiến tranh", "戰爭片": "Chiến tranh", "战争": "Chiến tranh", "戰爭": "Chiến tranh", "war": "Chiến tranh", "chientranh": "Chiến tranh",
	"西部片": "Miền Tây", "西部": "Miền Tây", "western": "Miền Tây", "mientay": "Miền Tây",
	"灾难片": "Thảm họa", "災難片": "Thảm họa", "灾难": "Thảm họa", "災難": "Thảm họa", "disaster": "Thảm họa", "thamhoa": "Thảm họa",

	// 2. Genre & Topic - Tâm lý & Đời sống
	"爱情片": "Tình cảm", "愛情片": "Tình cảm", "爱情": "Tình cảm", "愛情": "Tình cảm", "romance": "Tình cảm", "romantic": "Tình cảm", "tinhcam": "Tình cảm",
	"家庭片": "Gia đình", "家庭": "Gia đình", "family": "Gia đình", "giadinh": "Gia đình",
	"剧情片": "Chính kịch", "劇情片": "Chính kịch", "剧情": "Chính kịch", "劇情": "Chính kịch", "chinhkich": "Chính kịch", "tamly": "Chính kịch",
	"都市": "Đô thị hiện đại", "现代都市": "Đô thị hiện đại", "現代都市": "Đô thị hiện đại", "都市剧": "Đô thị hiện đại", "urban": "Đô thị hiện đại", "dothihiendai": "Đô thị hiện đại",
	"历史片": "Lịch sử", "歷史片": "Lịch sử", "历史": "Lịch sử", "歷史": "Lịch sử", "history": "Lịch sử", "historical": "Lịch sử", "lichsu": "Lịch sử",

	// 2. Genre & Topic - Kịch tính & Bí ẩn
	"恐怖片": "Kinh dị", "恐怖": "Kinh dị", "horror": "Kinh dị", "kinhdi": "Kinh dị",
	"惊悚片": "Giật gân", "驚悚片": "Giật gân", "惊悚": "Giật gân", "驚悚": "Giật gân", "thriller": "Giật gân", "giatgan": "Giật gân",
	"悬疑片": "Trinh thám", "懸疑片": "Trinh thám", "悬疑": "Trinh thám", "懸疑": "Trinh thám", "detective": "Trinh thám", "mystery": "Trinh thám", "trinhtham": "Trinh thám",
	"犯罪片": "Tội phạm", "犯罪": "Tội phạm", "crime": "Tội phạm", "toipham": "Tội phạm",

	// 2. Genre & Topic - Kỳ ảo & Viễn tưởng
	"科幻片": "Khoa học viễn tưởng", "科幻": "Khoa học viễn tưởng", "scifi": "Khoa học viễn tưởng", "sci-fi": "Khoa học viễn tưởng", "sciencefiction": "Khoa học viễn tưởng", "khoahocvientuong": "Khoa học viễn tưởng", "vientuong": "Khoa học viễn tưởng",
	"奇幻片": "Kỳ ảo / Giả tưởng", "奇幻": "Kỳ ảo / Giả tưởng", "魔幻": "Kỳ ảo / Giả tưởng", "fantasy": "Kỳ ảo / Giả tưởng", "kyao": "Kỳ ảo / Giả tưởng", "giatuong": "Kỳ ảo / Giả tưởng", "kyao/giatuong": "Kỳ ảo / Giả tưởng",
	"古装": "Cổ trang / Tiên hiệp", "古裝": "Cổ trang / Tiên hiệp", "古装片": "Cổ trang / Tiên hiệp", "古装剧": "Cổ trang / Tiên hiệp", "仙侠": "Cổ trang / Tiên hiệp", "仙俠": "Cổ trang / Tiên hiệp", "武侠": "Cổ trang / Tiên hiệp", "wuxia": "Cổ trang / Tiên hiệp", "xianxia": "Cổ trang / Tiên hiệp", "costume": "Cổ trang / Tiên hiệp", "cotrang": "Cổ trang / Tiên hiệp", "tienhiep": "Cổ trang / Tiên hiệp", "cotrang/tienhiep": "Cổ trang / Tiên hiệp",
	"穿越": "Xuyên không", "重生": "Xuyên không", "timetravel": "Xuyên không", "isekai": "Xuyên không", "xuyenkhong": "Xuyên không",

	// 2. Genre & Topic - Đặc thù & Giải trí
	"喜剧片": "Hài", "喜劇片": "Hài", "喜剧": "Hài", "喜劇": "Hài", "comedy": "Hài", "hai": "Hài", "haihuoc": "Hài",
	"音乐片": "Âm nhạc", "音樂片": "Âm nhạc", "音乐": "Âm nhạc", "音樂": "Âm nhạc", "歌舞": "Âm nhạc", "music": "Âm nhạc", "musical": "Âm nhạc", "amnhac": "Âm nhạc",
	"纪录片": "Tài liệu", "紀錄片": "Tài liệu", "记录片": "Tài liệu", "記錄片": "Tài liệu", "纪录": "Tài liệu", "记录": "Tài liệu", "documentary": "Tài liệu", "tailieu": "Tài liệu", "phimtailieu": "Tài liệu",
	"伦理片": "18+ / Gợi cảm", "倫理片": "18+ / Gợi cảm", "伦理": "18+ / Gợi cảm", "理论片": "18+ / Gợi cảm", "三级片": "18+ / Gợi cảm", "情色": "18+ / Gợi cảm", "erotic": "18+ / Gợi cảm", "adult": "18+ / Gợi cảm", "18+": "18+ / Gợi cảm", "18+/goicam": "18+ / Gợi cảm",
	"女频恋爱": "Ngôn tình / Nữ tần", "女頻戀愛": "Ngôn tình / Nữ tần", "女频": "Ngôn tình / Nữ tần", "甜宠": "Ngôn tình / Nữ tần", "ngontinh": "Ngôn tình / Nữ tần", "nutan": "Ngôn tình / Nữ tần", "ngontinh/nutan": "Ngôn tình / Nữ tần",
	"反转爽剧": "Sảng văn / Lật kèo", "反轉爽劇": "Sảng văn / Lật kèo", "反转爽": "Sảng văn / Lật kèo", "爽文": "Sảng văn / Lật kèo", "逆袭": "Sảng văn / Lật kèo", "战神": "Sảng văn / Lật kèo", "sangvan": "Sảng văn / Lật kèo", "latkeo": "Sảng văn / Lật kèo", "sangvan/latkeo": "Sảng văn / Lật kèo",
	"其他": "Khác", "其它": "Khác", "other": "Khác", "others": "Khác", "khac": "Khác",

	// 2. Genre & Topic - Bộ môn thể thao
	"足球": "Bóng đá", "football": "Bóng đá", "soccer": "Bóng đá", "bongda": "Bóng đá",
	"篮球": "Bóng rổ", "籃球": "Bóng rổ", "basketball": "Bóng rổ", "bongro": "Bóng rổ",
	"网球": "Quần vợt", "網球": "Quần vợt", "tennis": "Quần vợt", "quanvot": "Quần vợt",
	"台球": "Bi-a", "檯球": "Bi-a", "斯诺克": "Bi-a", "billiards": "Bi-a", "snooker": "Bi-a", "bi-a": "Bi-a", "bia": "Bi-a",
	"其他赛事": "Sự kiện thể thao khác", "综合体育": "Sự kiện thể thao khác", "sukienthethaokhac": "Sự kiện thể thao khác",

	// 3. Region (also mapped for category matching on regional dramas)
	"越南": "Việt Nam", "越南剧": "Việt Nam", "vietnam": "Việt Nam", "vietnamese": "Việt Nam",
	"中国": "Trung Quốc", "中國": "Trung Quốc", "中国大陆": "Trung Quốc", "中國大陸": "Trung Quốc", "大陆": "Trung Quốc", "内地": "Trung Quốc", "国产": "Trung Quốc", "国产剧": "Trung Quốc", "大陆剧": "Trung Quốc", "内地剧": "Trung Quốc", "china": "Trung Quốc", "mainlandchina": "Trung Quốc", "trungquoc": "Trung Quốc",
	"韩国": "Hàn Quốc", "韓國": "Hàn Quốc", "韩剧": "Hàn Quốc", "韩国剧": "Hàn Quốc", "韓國劇": "Hàn Quốc", "korea": "Hàn Quốc", "southkorea": "Hàn Quốc", "hanquoc": "Hàn Quốc",
	"日本": "Nhật Bản", "日剧": "Nhật Bản", "日本剧": "Nhật Bản", "japan": "Nhật Bản", "nhatban": "Nhật Bản",
	"欧美": "Âu Mỹ", "歐美": "Âu Mỹ", "美剧": "Âu Mỹ", "欧美剧": "Âu Mỹ", "美国": "Âu Mỹ", "美國": "Âu Mỹ", "英国": "Âu Mỹ", "英國": "Âu Mỹ", "法国": "Âu Mỹ", "德国": "Âu Mỹ", "usa": "Âu Mỹ", "us": "Âu Mỹ", "uk": "Âu Mỹ", "europe": "Âu Mỹ", "aumy": "Âu Mỹ",
	"香港": "Hồng Kông", "港剧": "Hồng Kông", "香港剧": "Hồng Kông", "中国香港": "Hồng Kông", "hongkong": "Hồng Kông", "hk": "Hồng Kông",
	"台湾": "Đài Loan", "台灣": "Đài Loan", "臺灣": "Đài Loan", "台剧": "Đài Loan", "台湾剧": "Đài Loan", "中国台湾": "Đài Loan", "taiwan": "Đài Loan", "dailoan": "Đài Loan",

	// 4. Meta Badges
	"ai": "AI", "ai短剧": "AI", "ai电影": "AI", "ai动画": "AI", "ai漫剧": "AI",
	"4k": "4K", "4k电影": "4K", "4k片": "4K", "uhd": "4K", "2160p": "4K",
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
	"新加坡": "Singapore", "singapore": "Singapore",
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
	"印地语": "Tiếng Hindi", "hindi": "Tiếng Hindi", "tienghindi": "Tiếng Hindi",
	"闽南语": "Tiếng Mân Nam", "閩南語": "Tiếng Mân Nam",
	"其他": "Khác", "其它": "Khác", "other": "Khác", "khac": "Khác",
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
	// Strip trailing Chinese generic suffixes and retry once.
	for _, suf := range []string{"片", "剧", "劇", "频道", "頻道", "大全"} {
		if strings.HasSuffix(k, suf) {
			if v, ok := categoryAliases[strings.TrimSuffix(k, suf)]; ok {
				return v, true
			}
		}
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
