package vi

import "testing"

func TestDefaultCategoryTreeCounts(t *testing.T) {
	groups := DefaultCategoryTree()
	if len(groups) != 4 {
		t.Fatalf("expected 4 top-level groups, got %d", len(groups))
	}
	wantCounts := map[string]int{
		"Phim điện ảnh": 36,
		"Phim bộ":       17,
		"Hoạt hình":     12,
		"Phim ngắn":     15,
	}
	for _, g := range groups {
		want, ok := wantCounts[g.Name]
		if !ok {
			t.Errorf("unexpected top-level group: %q", g.Name)
			continue
		}
		if len(g.Children) != want {
			t.Errorf("group %q has %d children, want %d", g.Name, len(g.Children), want)
		}
	}
}

func TestNormalizeCategory(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"电影", "Phim điện ảnh", true},
		{"电视剧", "Phim bộ", true},
		{"动漫", "Hoạt hình", true},
		{"短剧", "Phim ngắn", true},
		{"动作片", "Hành động", true},
		{"動作片", "Hành động", true},
		{"Action", "Hành động", true},
		{"喜剧片", "Hài hước", true},
		{"悬疑片", "Bí ẩn", true},
		{"犯罪片", "Hình sự", true},
		{"纪录片", "Tài liệu", true},
		{"4K", "Phim 4K", true},
		{"国产剧", "Phim Trung Quốc", true},
		{"国产动漫", "Hoạt hình Trung Quốc", true},
		{"反转爽剧", "Phim ngắn báo thù - Vả mặt", true},
		{"未知分类XYZ", "未知分类XYZ", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeCategory(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("NormalizeCategory(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
		if ok {
			got2, ok2 := NormalizeCategory(got)
			if got2 != got || !ok2 {
				t.Errorf("NormalizeCategory not idempotent for %q: got (%q, %v)", got, got2, ok2)
			}
		}
	}
}

func TestNormalizeCategoryWithParent(t *testing.T) {
	cases := []struct {
		name, parent, want string
		ok                 bool
	}{
		{"其他", "Phim điện ảnh", "Phim lẻ khác", true},
		{"其他", "Phim bộ", "Phim bộ khác", true},
		{"其他", "动漫", "Hoạt hình khác", true},
		{"其他", "短剧", "Phim ngắn khác", true},
		{"恐怖", "短剧", "Phim ngắn kinh dị", true},
		{"古装", "Phim ngắn", "Phim ngắn cổ trang tiên hiệp", true},
		{"未知子分类", "Phim bộ", "未知子分类", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeCategoryWithParent(tc.name, tc.parent)
		if got != tc.want || ok != tc.ok {
			t.Errorf("NormalizeCategoryWithParent(%q, %q) = (%q, %v), want (%q, %v)", tc.name, tc.parent, got, ok, tc.want, tc.ok)
		}
	}
}

func TestNormalizeRemarksEdgeCases(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"已完结", "Hoàn thành"},
		{"Completed", "Hoàn thành"},
		{"更新至第12集", "Tập 12"},
		{"更新至0集", "更新至0集"},
		{"全24集", "Trọn bộ 24 tập"},
		{"Ep 5", "Tập 5"},
		{"Tập 08", "Tập 8"},
		{"HD / 已完结", "HD / Hoàn thành"},
		{"FHD", "Full HD"},
		{"Custom raw note", "Custom raw note"},
	}
	for _, tc := range cases {
		got := NormalizeRemarks(tc.in)
		if got != tc.want {
			t.Errorf("NormalizeRemarks(%q) = %q, want %q", tc.in, got, tc.want)
		}
		got2 := NormalizeRemarks(got)
		if got2 != got {
			t.Errorf("NormalizeRemarks not idempotent for %q -> %q -> %q", tc.in, got, got2)
		}
	}
}

func TestFoldVietnamese(t *testing.T) {
	if got := FoldVietnamese("  Đô Thị   Hiện Đại  "); got != "do thi hien dai" {
		t.Fatalf("unexpected fold: %q", got)
	}
}
