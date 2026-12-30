# Thiết kế: Chuẩn hoá & Việt hoá triệt để GoFilm (`feat/viet-hoa`)

## 1. Understanding Summary

- **Mục tiêu:** Việt hoá và chuẩn hoá triệt để logic nghiệp vụ tiếng Việt trên nhánh `feat/viet-hoa` của `GoFilm` (trọng tâm: `categoryAlias`/`categoryKey`, `GenerateHashKey`, `GetSearchInfosByTags`, `GetSearchPage`, `HandleTagStr`, `CleanFilmName`, luồng thu thập dữ liệu vào DB và API `GET /api/manage/spider/class/cover`).
- **Dữ liệu hữu hạn:** Dùng bảng từ điển ánh xạ tĩnh (Trung giản/phồn, Anh, biến thể Việt → tiếng Việt chuẩn duy nhất) cho danh mục, thể loại, quốc gia, ngôn ngữ, nhãn lọc.
- **Dữ liệu tự do:** Giữ nguyên gốc cho tên phim, mô tả, diễn viên/đạo diễn; chỉ chuẩn hoá các mẫu trạng thái/ghi chú hữu hạn (`Remarks`) bằng quy tắc tĩnh có xử lý edge case.
- **Danh mục chưa có trong từ điển:** Khi `GET /api/manage/spider/class/cover` gặp danh mục không nhận diện được, **giữ nguyên tên gốc và ghi log cảnh báo**.
- **Ràng buộc tương thích:** Cho phép **clean reset** (thu thập lại DB/Redis từ đầu), không cần migration hay giữ hash key cũ. **Phải bảo toàn hợp đồng API/JSON với `client`.**
- **Ngoài phạm vi (Non-goals):** Không tích hợp API dịch tự động/LLM bên ngoài; không dọn riêng toàn bộ comment cũ nếu không đụng vào file đang sửa.

## 2. Assumptions (Giả định)

- **Hiệu năng:** Toàn bộ chuẩn hoá chạy in-memory (`map` và regex biên dịch sẵn), không phát sinh độ trễ đáng kể.
- **Quy mô & vận hành:** Tự host quy mô vừa/nhỏ; bảng từ điển đặt tập trung trong code Go, chưa cần giao diện quản trị từ điển riêng.
- **Độ tin cậy:** Hàm chuẩn hoá có tính luỹ đẳng (idempotent) và có unit test bao phủ Trung/Anh/Việt cùng các edge case.
- **Bảo mật:** Không đưa phụ thuộc mạng hay API key bên ngoài vào luồng chuẩn hoá.

## 3. Decision Log

| # | Quyết định | Phương án đã cân nhắc | Lý do chọn |
|---|-----------|----------------------|------------|
| 1 | Dùng bảng từ điển ánh xạ tĩnh cho tập dữ liệu hữu hạn | Tĩnh vs. tĩnh + API dịch vs. AI/LLM theo lô | Tốc độ tức thì, 100% nhất quán, không phụ thuộc dịch vụ ngoài |
| 2 | Giữ nguyên gốc dữ liệu tự do (tên phim, mô tả, diễn viên); chỉ chuẩn hoá mẫu trạng thái hữu hạn | Giữ nguyên vs. dịch API ngoài vs. chỉ tập trung nguồn Việt | Tránh dịch sai nghĩa tên/nội dung phim và giữ hệ thống độc lập |
| 3 | Danh mục chưa khớp trong `/api/manage/spider/class/cover`: giữ nguyên tên gốc + ghi log cảnh báo | Giữ gốc + log vs. gom vào `"Khác"` vs. bỏ qua | Không làm mất danh mục/phim, dễ phát hiện để bổ sung từ điển |
| 4 | Cho phép clean reset DB/Redis | Clean reset vs. migration giữ hash cũ | Cho phép sửa `GenerateHashKey` và tag tìm kiếm sạch sẽ nhất |
| 5 | Luôn bảo đảm 4 nhóm danh mục mặc định khi gọi `/api/manage/spider/class/cover` | Ghi đè từ nguồn vs. hợp nhất trên khung mặc định | Đảm bảo cây danh mục luôn chuẩn tiếng Việt dù nguồn là Trung/Anh/Việt |
| 6 | Tạo package tập trung `server/plugin/common/vi` + hợp nhất cây danh mục mặc định | Package tập trung vs. JSON ngoài vs. patch rời rạc | Một nguồn sự thật duy nhất, tránh trùng lặp/lệch logic, dễ test và bảo trì |

## 4. Bộ danh mục mặc định bắt buộc

### 4.1. Định dạng (Format)
- Phim điện ảnh
- Phim truyền hình
- Phim ngắn
- Hoạt hình
- Chương trình giải trí
- Thể thao
- Trailer
- Review / Phân tích

### 4.2. Thể loại & Chủ đề (Genre & Topic)
- **Hành động & Phiêu lưu:** Hành động, Phiêu lưu, Chiến tranh, Miền Tây, Thảm họa
- **Tâm lý & Đời sống:** Tình cảm, Gia đình, Chính kịch, Đô thị hiện đại, Lịch sử
- **Kịch tính & Bí ẩn:** Kinh dị, Giật gân, Trinh thám, Tội phạm
- **Kỳ ảo & Viễn tưởng:** Khoa học viễn tưởng, Kỳ ảo / Giả tưởng, Cổ trang / Tiên hiệp, Xuyên không
- **Đặc thù & Giải trí:** Hài, Âm nhạc, Tài liệu, 18+ / Gợi cảm, Ngôn tình / Nữ tần, Sảng văn / Lật kèo, Khác
- **Bộ môn thể thao:** Bóng đá, Bóng rổ, Quần vợt, Bi-a, Sự kiện thể thao khác

### 4.3. Quốc gia (Region)
- Việt Nam
- Trung Quốc
- Hàn Quốc
- Nhật Bản
- Âu Mỹ
- Hồng Kông
- Đài Loan

### 4.4. Nhãn kỹ thuật & Đặc tính (Meta Badges)
- AI
- 4K

## 5. Thiết kế chi tiết

### 5.1. Package `server/plugin/common/vi`
Không import `model/system` hay `spider` để tránh import cycle.
- `taxonomy.go`: Định nghĩa `DefaultCategoryTree()` trả về đúng 4 nhóm mặc định với ID ổn định tách biệt ID nguồn ngoài.
- `dictionary.go`: Từ điển ánh xạ tĩnh Trung giản/phồn, Anh, biến thể Việt → tên chuẩn:
  - `NormalizeCategory(name string) (string, bool)`
  - `NormalizeArea(name string) (string, bool)`
  - `NormalizeLanguage(name string) (string, bool)`
  - `NormalizePlot(name string) (string, bool)`
  - `FoldVietnamese(s string) string` (chữ thường, NFD bỏ dấu, `đ/Đ → d`)
  - `CategoryKey(name string) string`
- `status.go`: `NormalizeRemarks(raw string) string` chuẩn hoá các mẫu trạng thái hữu hạn (`已完结`/`Completed`/`Full` → `Hoàn thành`, `更新至第X集`/`Ep X` → `Tập X`, chất lượng `HD`/`4K`/`TS`/`CAM`, xử lý nhiều phần tử phân tách bằng `/`, số tập `0`, chuỗi rỗng hoặc không khớp giữ nguyên gốc).

### 5.2. `CollectCategory` (`/api/manage/spider/class/cover`) & `CategoryMapping`
- Khởi tạo cây kết quả từ `vi.DefaultCategoryTree()`.
- Với từng node trong `remoteTree` từ nguồn thu thập chính:
  - Khớp `vi.NormalizeCategory` → gộp vào node chuẩn mặc định và cập nhật rule `RemoteId → LocalId` trong `CategoryMapping`.
  - Chưa khớp → giữ nguyên tên gốc ở đúng cấp (tránh đụng ID) và ghi log `[WARN] Unmapped category: id=%d pid=%d name=%q`.
- Lưu cây kết quả qua `system.SaveCategoryTree(...)`.
- Thay `categoryAlias` và `categoryKey` trong `CategoryMapping.go` bằng `vi.CategoryKey`.
- Giữ nguyên cấu trúc JSON response của API và hợp đồng `CategoryTree`/`SearchTag` cho `client`.

### 5.3. Chuẩn hoá nghiệp vụ & Luồng ghi DB
- **`CleanFilmName` (`StringUtil.go`):** Biên dịch regex một lần ở package level; giữ mẫu nhiễu Trung/Anh và bổ sung mẫu Việt (`Phần \d+`, `Mùa \d+`, `Tập \d+`, `Bản điện ảnh`, `Bản chiếu rạp`, `Vietsub`, `Thuyết minh`, `Lồng tiếng`, `Trọn bộ`, `Hoàn tất`, `Cập nhật`, `CAM`, `TS`, `HDCAM`). Chỉ cắt hậu tố có dấu phân cách rõ ràng.
- **`GenerateHashKey` (`Movies.go`):** Bổ sung `vi.FoldVietnamese`, quy đổi mùa/bản điện ảnh tiếng Việt (`phần`, `mùa` → `s`; `bản điện ảnh`, `chiếu rạp` → `ovo`), giữ quy đổi Trung/La Mã cũ và loại bỏ ký tự trang trí.
- **Luồng thu thập DB:** Chuẩn hoá `Area`, `Language`, `Class`/`SubTitle`, `Remarks` trước khi ghi; giữ nguyên gốc `Name`, `Blurb`, `Content`, `Actor`, `Director`.
- **`HandleTagStr`, `GetSearchInfosByTags`, `GetSearchPage`:** Chuẩn hoá nhãn hiển thị/so khớp bằng `vi.Normalize*` và `vi.FoldVietnamese`; giữ nguyên schema `Name`/`Value` và giá trị `"other"` cho `client`.

### 5.4. Chiến lược kiểm thử
- Unit test cho `server/plugin/common/vi` (Trung giản/phồn, Anh, Việt có/không dấu, idempotency, edge cases cho `NormalizeRemarks` và `CleanFilmName`).
- Test `CollectCategory` đảm bảo luôn đủ 4 nhóm mặc định và ghi cảnh báo khi gặp danh mục lạ.
- Chạy `go test ./...` và kiểm tra build cả `server` và `client`.
