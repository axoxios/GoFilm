package vi

import "testing"

func TestNormalizeCategory(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"动作片", "Hành động", true},
		{"動作片", "Hành động", true},
		{"Action", "Hành động", true},
		{"hanh dong", "Hành động", true},
		{"Hành động", "Hành động", true},
		{"电影", "Phim điện ảnh", true},
		{"电视剧", "Phim truyền hình", true},
		{"纪录片", "Tài liệu", true},
		{"记录片", "Tài liệu", true},
		{"4K", "4K", true},
		{"AI短剧", "AI", true},
		{"未知分类XYZ", "未知分类XYZ", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeCategory(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("NormalizeCategory(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
		// Idempotency check
		if ok {
			got2, ok2 := NormalizeCategory(got)
			if got2 != got || !ok2 {
				t.Errorf("NormalizeCategory not idempotent for %q: got (%q, %v)", got, got2, ok2)
			}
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
		{"更新至0集", "更新至0集"}, // edge case: episode 0 preserved
		{"全24集", "Trọn bộ 24 tập"},
		{"Ep 5", "Tập 5"},
		{"Tập 08", "Tập 8"},
		{"HD / 已完结", "HD / Hoàn thành"},
		{"FHD", "Full HD"},
		{"Custom raw note", "Custom raw note"}, // unmatched preserved verbatim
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
