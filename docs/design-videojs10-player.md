# Thiết kế: Tích hợp Video.js 10 (tiếng Việt) cho GoFilm

**Ngày:** 2026-12-31  
**Phạm vi:** `GoFilm/client` (Vue 3 + Vite + TypeScript)

## 1. Tóm tắt hiểu biết (Understanding Summary)

- **Mục tiêu:** Thay thế trình phát `iframe` ngoài (giao diện tiếng Trung) bằng trình phát tự chủ **Video.js 10** (`@videojs/html@10.10.0`, preset `video`, skin `default`, packaged qua `npm`, không extensions) với giao diện **tiếng Việt**.
- **Định dạng hỗ trợ:** Phát trực tiếp luồng **HLS (`.m3u8`)** qua `<hlsjs-video>` và tệp **video HTML5 (`.mp4`, `.webm`, `.mov`, `.m4v`)** qua `<video>` trong cùng một component.
- **Định tuyến nguồn phát:**
  - Nguồn `jlplayer` (trang chia sẻ `https://jimaoys*.com/s/<32-hex>`): **giữ nguyên `JuliangShare`** hiện tại.
  - Nguồn `.m3u8` / video trực tiếp (`jlm3u8`, `gfm3u8`, `m3u8`, nguồn ngoài): **mặc định phát bằng Video.js 10**.
  - Cổng `playerUrl` (`iframe` cũ): chỉ dùng khi quản trị viên chủ động cấu hình riêng hoặc khi URL không phải link video trực tiếp.
- **Non-goals (ngoài phạm vi):** Không trích xuất/reverse-engineer stream từ HTML của `jlplayer`, không làm lại danmaku hay telemetry riêng của Juliang, không cài extension (Google Cast, Mux Data).

## 2. Giả định & Ràng buộc phi chức năng

- **Đa ngôn ngữ:** Bọc player trong `<media-i18n lang="vi">`; nếu gói `vi` mặc định thiếu chuỗi hoặc dịch chưa sát nghĩa, ghi đè/bổ sung qua `registerI18n('vi', ...)`.
- **Tiến độ xem:** Tiếp tục dùng `matchingProgress(...)`, API lịch sử xem và cơ chế throttle 15 giây có sẵn trong `Play.vue`.
- **Hiệu năng & bundle:** Lazy-load `VideoJsPlayer.vue` bằng `defineAsyncComponent` để không làm tăng bundle các trang ngoài `/vod/play`.
- **Môi trường:** Build và test dưới Node.js 24 LTS (`npm`).
- **Tương thích trình duyệt:** Chrome/Edge/Firefox hiện đại qua MSE (`hls.js`) và Safari/iOS (native HLS hoặc MSE tuỳ engine).
- **Bảo mật & CORS:** Phát trực tiếp từ trình duyệt; không proxy luồng video qua backend Go (nếu nguồn `.m3u8` chặn CORS, hiển thị lỗi tiếng Việt rõ ràng và gợi ý chuyển tuyến/báo lỗi).

## 3. Rủi ro chính & Giảm thiểu

- **Nguồn `.m3u8` bên thứ ba chặn CORS hoặc playlist lỗi:** Dùng `<hlsjs-video>` (`hls.js` đầy đủ) để tương thích rộng nhất; bắt sự kiện `error` và hiển thị thông báo tiếng Việt kèm nút Thử lại / gợi ý chuyển tuyến.
- **URL `.m3u8` không có đuôi rõ ràng (vd. `/playlist?token=...`):** Nhận diện bổ sung qua `playFrom` (nếu là `jlm3u8`, `gfm3u8`, `m3u8`) để không rơi nhầm sang `iframe`.
- **Nhấp nháy player khi chờ `siteConfig`:** Chờ `playerUrl !== undefined` trước khi mount `VideoJsPlayer` hoặc `iframe`.

## 4. Decision Log

| # | Quyết định | Phương án khác đã xét | Lý do chọn |
|---|---|---|---|
| 1 | Dùng Video.js 10 (`@videojs/html@10.10.0`, preset `video`, skin `default`, packaged) | Việt hóa ArtPlayer trong `srcdoc`; trỏ `playerUrl` ngoài | Tự chủ player hoàn toàn và hỗ trợ i18n tiếng Việt gốc |
| 2 | Chọn Phương án 1 (`<hlsjs-video>` + `<video>`) | `<hls-video>` nhẹ; tự copy/eject source skin | Tương thích HLS rộng nhất, hỗ trợ cả MP4/WebM, ít công bảo trì |
| 3 | Chỉ dùng Video.js 10 cho nguồn `.m3u8`/video trực tiếp; giữ `JuliangShare` cho `jlplayer` | Bóc tách `share-boot` của `jlplayer`; bỏ hoàn toàn `JuliangShare` | Tránh rủi ro reverse-engineer API riêng của Juliang |
| 4 | Mặc định Video.js 10 cho video trực tiếp; chỉ dùng `playerUrl` khi admin cấu hình riêng | Bỏ qua `playerUrl`; thêm nút chuyển tay | Tối giản cấu hình và giữ linh hoạt cho quản trị viên |
| 5 | Lazy-load `VideoJsPlayer.vue` qua `defineAsyncComponent` | Import tĩnh trong `Play.vue` | Giữ bundle trang chủ/danh sách phim gọn nhẹ |

## 5. Thiết kế chi tiết

### 5.1 Cài đặt & cấu hình Vite
- Cài `@videojs/html@10.10.0` và `@videojs/hlsjs-video` trong `GoFilm/client`.
- Cấu hình `template.compilerOptions.isCustomElement` trong `vite.config.ts` cho:
  `video-player`, `video-skin`, `media-i18n`, `hlsjs-video`.

### 5.2 Hàm định tuyến `resolvePlaybackMode(source, playFrom, playerUrl)`
Đặt trong `src/utils/juliangPlayer.ts`, trả về `{ mode, src }`:
1. `isJuliangShare(source, playFrom)` → `{ mode: 'juliang', src: source }`
2. `playerUrl` hợp lệ (`https?://...`) do admin cấu hình → `{ mode: 'iframe', src: buildPlayerUrl(...) }`
3. URL hợp lệ có đuôi `.m3u8` (bỏ qua query/hash) hoặc `playFrom` là `jlm3u8` / `gfm3u8` / `m3u8` → `{ mode: 'videojs-hls', src: source }`
4. URL hợp lệ có đuôi `.mp4`, `.webm`, `.mov`, `.m4v` → `{ mode: 'videojs-native', src: source }`
5. Trường hợp còn lại → `{ mode: 'iframe', src: buildPlayerUrl(...) }`

### 5.3 Component `src/components/media/VideoJsPlayer.vue`
- **Props:** `src: string`, `kind: 'hls' | 'native'`, `resumeSeconds: number`, `poster?: string`.
- **Emits:** `progress: [{ progress: number; duration: number }]`, `error: [message: string]`.
- **Template:**
  - `<media-i18n lang="vi">` → `<video-player>` → `<video-skin>` → `<hlsjs-video>` (`kind === 'hls'`) hoặc `<video>` (`kind === 'native'`).
  - Styling: `video-skin { display: block; width: 100%; aspect-ratio: 16 / 9; }`.
- **Tiếng Việt:** Import i18n và đăng ký/ghi đè qua `registerI18n('vi', ...)` nếu cần chuẩn hóa nhãn.
- **Resume & Progress:**
  - Trên `loadedmetadata`: tua `currentTime = resumeSeconds` một lần nếu `resumeSeconds >= 5` và `resumeSeconds < duration - 5`.
  - Trên `timeupdate`: emit `{ progress: currentTime, duration }`.
- **Xử lý lỗi:** Bắt sự kiện `error`, hiển thị overlay tiếng Việt kèm nút **Thử lại** và gợi ý chuyển luồng phát/báo lỗi.
- **Dọn dẹp:** Gỡ listener và dừng phát trong `onBeforeUnmount`.

### 5.4 Tích hợp `src/views/Play.vue`
- Dùng `defineAsyncComponent` để nạp `VideoJsPlayer.vue`.
- Chờ `playerUrl !== undefined` trước khi chọn `VideoJsPlayer` hoặc `iframe`.
- Render theo `playback.mode` với `:key="playback.mode + ':' + playback.src"`:
  - `'juliang'` → `<JuliangShare ... />`
  - `'videojs-hls'` / `'videojs-native'` → `<VideoJsPlayer ... />`
  - `'iframe'` → `<iframe ... />`

## 6. Chiến lược kiểm thử

1. **Unit test (`src/utils/juliangPlayer.test.mjs`):** kiểm thử đầy đủ các nhánh của `resolvePlaybackMode` (`jlplayer`, `playerUrl` hợp lệ/không hợp lệ, `.m3u8` kèm query, `.mp4`/`.webm`, `playFrom` chứa `m3u8`, URL fallback).
2. **Build check:** chạy `npm run build` bằng Node 24 LTS, đảm bảo không lỗi TypeScript và không cảnh báo custom element từ Vue.
3. **Kiểm tra thủ công trên trình duyệt:** test nguồn `.m3u8`, tệp `.mp4`, và nguồn `jlplayer` (vẫn dùng `JuliangShare`); xác nhận giao diện tiếng Việt, tua tiếp (`resume`), chọn chất lượng, toàn màn hình và PiP.
