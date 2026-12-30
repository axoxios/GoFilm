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

// Reserved ID ranges keep canonical defaults separate from unmapped remote IDs (2000+).
const (
	GroupMovieID      int64 = 1000
	GroupSeriesID     int64 = 1100
	GroupAnimationID  int64 = 1200
	GroupShortDramaID int64 = 1400
)

// DefaultCategoryTree returns a fresh copy of the required 4-group Vietnamese taxonomy.
// Structure is strictly 2-level (group -> items) to stay compatible with CategoryMatcher and client UI.
func DefaultCategoryTree() []*CategoryNode {
	return []*CategoryNode{
		{
			Id:   GroupMovieID,
			Pid:  0,
			Name: "Phim điện ảnh",
			Show: true,
			Children: []*CategoryNode{
				{Id: 1001, Pid: GroupMovieID, Name: "Hành động", Show: true},
				{Id: 1002, Pid: GroupMovieID, Name: "Hài hước", Show: true},
				{Id: 1003, Pid: GroupMovieID, Name: "Tình cảm", Show: true},
				{Id: 1004, Pid: GroupMovieID, Name: "Khoa học viễn tưởng", Show: true},
				{Id: 1005, Pid: GroupMovieID, Name: "Kinh dị", Show: true},
				{Id: 1006, Pid: GroupMovieID, Name: "Chính kịch", Show: true},
				{Id: 1007, Pid: GroupMovieID, Name: "Bí ẩn", Show: true},
				{Id: 1008, Pid: GroupMovieID, Name: "Giật gân", Show: true},
				{Id: 1009, Pid: GroupMovieID, Name: "Hình sự", Show: true},
				{Id: 1010, Pid: GroupMovieID, Name: "Kỳ ảo", Show: true},
				{Id: 1011, Pid: GroupMovieID, Name: "Phiêu lưu", Show: true},
				{Id: 1012, Pid: GroupMovieID, Name: "Chiến tranh", Show: true},
				{Id: 1013, Pid: GroupMovieID, Name: "Lịch sử", Show: true},
				{Id: 1014, Pid: GroupMovieID, Name: "Thảm họa", Show: true},
				{Id: 1015, Pid: GroupMovieID, Name: "Tài liệu", Show: true},
				{Id: 1016, Pid: GroupMovieID, Name: "Hoạt hình", Show: true},
				{Id: 1017, Pid: GroupMovieID, Name: "Gia đình", Show: true},
				{Id: 1018, Pid: GroupMovieID, Name: "Âm nhạc", Show: true},
				{Id: 1019, Pid: GroupMovieID, Name: "Viễn Tây", Show: true},
				{Id: 1020, Pid: GroupMovieID, Name: "Siêu anh hùng", Show: true},
				{Id: 1021, Pid: GroupMovieID, Name: "Võ thuật - Kiếm hiệp", Show: true},
				{Id: 1022, Pid: GroupMovieID, Name: "Cổ trang", Show: true},
				{Id: 1023, Pid: GroupMovieID, Name: "Học đường", Show: true},
				{Id: 1024, Pid: GroupMovieID, Name: "Thể thao", Show: true},
				{Id: 1025, Pid: GroupMovieID, Name: "Tiểu sử", Show: true},
				{Id: 1026, Pid: GroupMovieID, Name: "Tâm lý tội phạm", Show: true},
				{Id: 1027, Pid: GroupMovieID, Name: "Sinh tồn", Show: true},
				{Id: 1028, Pid: GroupMovieID, Name: "Phim truyền hình", Show: true},
				{Id: 1029, Pid: GroupMovieID, Name: "Tâm lý 18+", Show: true},
				{Id: 1030, Pid: GroupMovieID, Name: "Phim chiếu rạp", Show: true},
				{Id: 1031, Pid: GroupMovieID, Name: "Phim độc quyền", Show: true},
				{Id: 1032, Pid: GroupMovieID, Name: "Phim thuyết minh", Show: true},
				{Id: 1033, Pid: GroupMovieID, Name: "Review phim", Show: true},
				{Id: 1034, Pid: GroupMovieID, Name: "Trailer", Show: true},
				{Id: 1035, Pid: GroupMovieID, Name: "Phim 4K", Show: true},
				{Id: 1036, Pid: GroupMovieID, Name: "Phim lẻ khác", Show: true},
			},
		},
		{
			Id:   GroupSeriesID,
			Pid:  0,
			Name: "Phim bộ",
			Show: true,
			Children: []*CategoryNode{
				{Id: 1101, Pid: GroupSeriesID, Name: "Phim Trung Quốc", Show: true},
				{Id: 1102, Pid: GroupSeriesID, Name: "Phim Hồng Kông", Show: true},
				{Id: 1103, Pid: GroupSeriesID, Name: "Phim Đài Loan", Show: true},
				{Id: 1104, Pid: GroupSeriesID, Name: "Phim Hàn Quốc", Show: true},
				{Id: 1105, Pid: GroupSeriesID, Name: "Phim Nhật Bản", Show: true},
				{Id: 1106, Pid: GroupSeriesID, Name: "Phim Âu Mỹ", Show: true},
				{Id: 1107, Pid: GroupSeriesID, Name: "Phim Việt Nam", Show: true},
				{Id: 1108, Pid: GroupSeriesID, Name: "Phim Thái Lan", Show: true},
				{Id: 1109, Pid: GroupSeriesID, Name: "Phim Ấn Độ", Show: true},
				{Id: 1110, Pid: GroupSeriesID, Name: "Phim Philippines", Show: true},
				{Id: 1111, Pid: GroupSeriesID, Name: "Phim Singapore", Show: true},
				{Id: 1112, Pid: GroupSeriesID, Name: "Phim Tây Ban Nha", Show: true},
				{Id: 1113, Pid: GroupSeriesID, Name: "Phim cung đấu", Show: true},
				{Id: 1114, Pid: GroupSeriesID, Name: "Phim huyền huyễn", Show: true},
				{Id: 1115, Pid: GroupSeriesID, Name: "Phim LGBT", Show: true},
				{Id: 1116, Pid: GroupSeriesID, Name: "Phim tài liệu", Show: true},
				{Id: 1117, Pid: GroupSeriesID, Name: "Phim bộ khác", Show: true},
			},
		},
		{
			Id:   GroupAnimationID,
			Pid:  0,
			Name: "Hoạt hình",
			Show: true,
			Children: []*CategoryNode{
				{Id: 1201, Pid: GroupAnimationID, Name: "Hoạt hình Trung Quốc", Show: true},
				{Id: 1202, Pid: GroupAnimationID, Name: "Hoạt hình Nhật Bản", Show: true},
				{Id: 1203, Pid: GroupAnimationID, Name: "Hoạt hình Âu Mỹ", Show: true},
				{Id: 1204, Pid: GroupAnimationID, Name: "Hoạt hình Hàn Quốc", Show: true},
				{Id: 1205, Pid: GroupAnimationID, Name: "Hoạt hình Việt Nam", Show: true},
				{Id: 1206, Pid: GroupAnimationID, Name: "Hoạt hình thiếu nhi", Show: true},
				{Id: 1207, Pid: GroupAnimationID, Name: "Hoạt hình người lớn", Show: true},
				{Id: 1208, Pid: GroupAnimationID, Name: "Hoạt hình 3D", Show: true},
				{Id: 1209, Pid: GroupAnimationID, Name: "Hoạt hình AI", Show: true},
				{Id: 1210, Pid: GroupAnimationID, Name: "Phim hoạt hình chiếu rạp", Show: true},
				{Id: 1211, Pid: GroupAnimationID, Name: "Truyện tranh động", Show: true},
				{Id: 1212, Pid: GroupAnimationID, Name: "Hoạt hình khác", Show: true},
			},
		},
		{
			Id:   GroupShortDramaID,
			Pid:  0,
			Name: "Phim ngắn",
			Show: true,
			Children: []*CategoryNode{
				{Id: 1401, Pid: GroupShortDramaID, Name: "Phim ngắn cổ trang tiên hiệp", Show: true},
				{Id: 1402, Pid: GroupShortDramaID, Name: "Phim ngắn xuyên không", Show: true},
				{Id: 1403, Pid: GroupShortDramaID, Name: "Phim ngắn trọng sinh", Show: true},
				{Id: 1404, Pid: GroupShortDramaID, Name: "Phim ngắn hệ thống", Show: true},
				{Id: 1405, Pid: GroupShortDramaID, Name: "Phim ngắn bí ẩn kỳ ảo", Show: true},
				{Id: 1406, Pid: GroupShortDramaID, Name: "Phim ngắn đô thị", Show: true},
				{Id: 1407, Pid: GroupShortDramaID, Name: "Phim ngắn tổng tài", Show: true},
				{Id: 1408, Pid: GroupShortDramaID, Name: "Phim ngắn ngôn tình", Show: true},
				{Id: 1409, Pid: GroupShortDramaID, Name: "Phim ngắn báo thù - Vả mặt", Show: true},
				{Id: 1410, Pid: GroupShortDramaID, Name: "Phim ngắn drama", Show: true},
				{Id: 1411, Pid: GroupShortDramaID, Name: "Phim ngắn hài hước", Show: true},
				{Id: 1412, Pid: GroupShortDramaID, Name: "Phim ngắn kinh dị", Show: true},
				{Id: 1413, Pid: GroupShortDramaID, Name: "Phim ngắn gia đình", Show: true},
				{Id: 1414, Pid: GroupShortDramaID, Name: "Phim ngắn gợi cảm", Show: true},
				{Id: 1415, Pid: GroupShortDramaID, Name: "Phim ngắn khác", Show: true},
			},
		},
	}
}
