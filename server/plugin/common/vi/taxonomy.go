package vi

// CategoryNode describes a canonical category in the default Vietnamese taxonomy.
// It is intentionally decoupled from model/system to prevent import cycles.
type CategoryNode struct {
	Id       int64
	Pid      int64
	Name     string
	Show     bool
	Children []*CategoryNode
}

// Reserved ID ranges keep canonical defaults separate from unmapped remote IDs.
const (
	GroupFormatID    int64 = 1000
	GroupGenreID     int64 = 1100
	GroupRegionID    int64 = 1200
	GroupMetaBadgeID int64 = 1300
)

// DefaultCategoryTree returns a fresh copy of the required 4-group Vietnamese taxonomy.
// Structure is strictly 2-level (group -> items) to stay compatible with CategoryMatcher and client UI.
func DefaultCategoryTree() []*CategoryNode {
	return []*CategoryNode{
		{
			Id:   GroupFormatID,
			Pid:  0,
			Name: "Định dạng",
			Show: true,
			Children: []*CategoryNode{
				{Id: 1001, Pid: GroupFormatID, Name: "Phim điện ảnh", Show: true},
				{Id: 1002, Pid: GroupFormatID, Name: "Phim truyền hình", Show: true},
				{Id: 1003, Pid: GroupFormatID, Name: "Phim ngắn", Show: true},
				{Id: 1004, Pid: GroupFormatID, Name: "Hoạt hình", Show: true},
				{Id: 1005, Pid: GroupFormatID, Name: "Chương trình giải trí", Show: true},
				{Id: 1006, Pid: GroupFormatID, Name: "Thể thao", Show: true},
				{Id: 1007, Pid: GroupFormatID, Name: "Trailer", Show: true},
				{Id: 1008, Pid: GroupFormatID, Name: "Review / Phân tích", Show: true},
			},
		},
		{
			Id:   GroupGenreID,
			Pid:  0,
			Name: "Thể loại & Chủ đề",
			Show: true,
			Children: []*CategoryNode{
				// Hành động & Phiêu lưu
				{Id: 1101, Pid: GroupGenreID, Name: "Hành động", Show: true},
				{Id: 1102, Pid: GroupGenreID, Name: "Phiêu lưu", Show: true},
				{Id: 1103, Pid: GroupGenreID, Name: "Chiến tranh", Show: true},
				{Id: 1104, Pid: GroupGenreID, Name: "Miền Tây", Show: true},
				{Id: 1105, Pid: GroupGenreID, Name: "Thảm họa", Show: true},
				// Tâm lý & Đời sống
				{Id: 1106, Pid: GroupGenreID, Name: "Tình cảm", Show: true},
				{Id: 1107, Pid: GroupGenreID, Name: "Gia đình", Show: true},
				{Id: 1108, Pid: GroupGenreID, Name: "Chính kịch", Show: true},
				{Id: 1109, Pid: GroupGenreID, Name: "Đô thị hiện đại", Show: true},
				{Id: 1110, Pid: GroupGenreID, Name: "Lịch sử", Show: true},
				// Kịch tính & Bí ẩn
				{Id: 1111, Pid: GroupGenreID, Name: "Kinh dị", Show: true},
				{Id: 1112, Pid: GroupGenreID, Name: "Giật gân", Show: true},
				{Id: 1113, Pid: GroupGenreID, Name: "Trinh thám", Show: true},
				{Id: 1114, Pid: GroupGenreID, Name: "Tội phạm", Show: true},
				// Kỳ ảo & Viễn tưởng
				{Id: 1115, Pid: GroupGenreID, Name: "Khoa học viễn tưởng", Show: true},
				{Id: 1116, Pid: GroupGenreID, Name: "Kỳ ảo / Giả tưởng", Show: true},
				{Id: 1117, Pid: GroupGenreID, Name: "Cổ trang / Tiên hiệp", Show: true},
				{Id: 1118, Pid: GroupGenreID, Name: "Xuyên không", Show: true},
				// Đặc thù & Giải trí
				{Id: 1119, Pid: GroupGenreID, Name: "Hài", Show: true},
				{Id: 1120, Pid: GroupGenreID, Name: "Âm nhạc", Show: true},
				{Id: 1121, Pid: GroupGenreID, Name: "Tài liệu", Show: true},
				{Id: 1122, Pid: GroupGenreID, Name: "18+ / Gợi cảm", Show: true},
				{Id: 1123, Pid: GroupGenreID, Name: "Ngôn tình / Nữ tần", Show: true},
				{Id: 1124, Pid: GroupGenreID, Name: "Sảng văn / Lật kèo", Show: true},
				{Id: 1125, Pid: GroupGenreID, Name: "Khác", Show: true},
				// Bộ môn thể thao
				{Id: 1126, Pid: GroupGenreID, Name: "Bóng đá", Show: true},
				{Id: 1127, Pid: GroupGenreID, Name: "Bóng rổ", Show: true},
				{Id: 1128, Pid: GroupGenreID, Name: "Quần vợt", Show: true},
				{Id: 1129, Pid: GroupGenreID, Name: "Bi-a", Show: true},
				{Id: 1130, Pid: GroupGenreID, Name: "Sự kiện thể thao khác", Show: true},
			},
		},
		{
			Id:   GroupRegionID,
			Pid:  0,
			Name: "Quốc gia",
			Show: true,
			Children: []*CategoryNode{
				{Id: 1201, Pid: GroupRegionID, Name: "Việt Nam", Show: true},
				{Id: 1202, Pid: GroupRegionID, Name: "Trung Quốc", Show: true},
				{Id: 1203, Pid: GroupRegionID, Name: "Hàn Quốc", Show: true},
				{Id: 1204, Pid: GroupRegionID, Name: "Nhật Bản", Show: true},
				{Id: 1205, Pid: GroupRegionID, Name: "Âu Mỹ", Show: true},
				{Id: 1206, Pid: GroupRegionID, Name: "Hồng Kông", Show: true},
				{Id: 1207, Pid: GroupRegionID, Name: "Đài Loan", Show: true},
			},
		},
		{
			Id:   GroupMetaBadgeID,
			Pid:  0,
			Name: "Nhãn kỹ thuật & Đặc tính",
			Show: true,
			Children: []*CategoryNode{
				{Id: 1301, Pid: GroupMetaBadgeID, Name: "AI", Show: true},
				{Id: 1302, Pid: GroupMetaBadgeID, Name: "4K", Show: true},
			},
		},
	}
}
