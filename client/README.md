# Film Client

## Giới thiệu

- Client là phần frontend của dự án, được xây dựng bằng Vite, sử dụng vue3 + ts.
- Trang người dùng (frontend) và trang quản trị dùng chung một bộ biến thiết kế (`src/styles/tokens.css`): nền màu be ấm, màu nhấn vàng kim, tiêu đề phông chữ có chân (serif), hỗ trợ chế độ tối (dark mode).
- Không phụ thuộc vào thư viện UI component bên ngoài: frontend dùng CSS viết tay, trang quản trị sử dụng các component tự xây dựng trong `src/components/ui`.
- Sử dụng Axios để gửi yêu cầu tới backend, các API đều thống nhất dưới đường dẫn `/api`; khi triển khai, backend Go sẽ trực tiếp phục vụ các tệp build.

## Cấu trúc dự án

- `components/common`, `layout`, `media`: các component dùng chung cho frontend (header/footer, thẻ poster, thanh cuộn ngang, thẻ bảng xếp hạng, phân trang...)
- `components/ui`: các component của trang quản trị, được import thống nhất từ `@/components/ui`
  - `UiButton` `UiIcon` `UiTag` `UiSwitch` `UiRadioGroup`
  - `UiInput` (text / password / textarea) `UiNumber` `UiSelect` (chọn đơn / chọn nhiều / lọc / tìm kiếm từ xa) `UiDateRange`
  - `UiField` (mục biểu mẫu) `UiDialog` `UiTable` (slot `#cell-<key>`, sắp xếp cục bộ, hiển thị dạng thẻ trên màn hình hẹp) `UiPagination` `UiUpload` `UiPageHead`
- `utils`
  - `request.ts`: đóng gói Axios, tự động đính kèm/làm mới thông tin xác thực đăng nhập, hiển thị thanh tiến trình ở đầu trang khi gửi yêu cầu
  - `toast.ts`: thông báo nhanh (toast), `toast.success()` / `toast.error()` / `toast.result(resp)`
  - `confirm.ts`: hộp thoại xác nhận, `await confirm({ title, message, danger })` trả về `true/false`
  - `preview.ts`: xem trước hình ảnh toàn màn hình, `Preview(urls, index)`
  - `upload.ts`: tải hình ảnh lên `/manage/file/upload`, trả về đường dẫn hình ảnh
- `styles`: `tokens.css` (biến thiết kế), `base.css` (reset CSS và các class dùng chung), `ui.css` (style toàn cục cho component tự xây dựng), `admin.css` (bố cục trang quản trị)
- `views`: các trang frontend; `views/manage`: các trang quản trị
- `router/router.ts`: bảng định tuyến (route), các trang quản trị được tải theo nhu cầu (lazy load); đường dẫn trang quản trị là `/admin/*` (đường dẫn cũ `/manage/*` được chuyển hướng), người không phải quản trị viên khi truy cập sẽ chuyển tới `/admin/login`; đường dẫn `/login` và `/register` ở frontend dành cho người dùng đăng nhập và đăng ký

```text
client
├─ public/favicon.ico
├─ src
│  ├─ components
│  │  ├─ common        EmptyState.vue / Pagination.vue
│  │  ├─ layout        AppHeader.vue / AppFooter.vue / Marquee.vue
│  │  ├─ media         HeroBanner.vue / PosterCard.vue / PosterRail.vue / RankCard.vue / SectionHeader.vue
│  │  └─ ui            Ui*.vue / index.ts / types.ts
│  ├─ router/router.ts
│  ├─ styles           tokens.css / base.css / ui.css / admin.css
│  ├─ utils            confirm / cookie / format / preview / request / theme / toast / token / upload
│  ├─ views
│  │  ├─ Home / Detail / Play / Browse / Search / Rank / Topic / TopicDetail / Login / NotFound
│  │  └─ manage
│  │     ├─ ManageHome.vue   Khung giao diện quản trị (thanh bên + thanh trên cùng + đổi mật khẩu)
│  │     ├─ Index.vue        Tổng quan trang quản trị
│  │     ├─ Roadmap.vue      Kế hoạch phát triển (hiển thị tệp PLAN.md ở thư mục gốc)
│  │     ├─ collect          CollectManage.vue / FailureRecord.vue
│  │     ├─ cron             CronManage.vue
│  │     ├─ file             FileUpload.vue
│  │     ├─ film             Film.vue / FilmAdd.vue / FilmClass.vue
│  │     └─ system           SiteConfig.vue / Banners.vue / TopicManage.vue
│  ├─ App.vue
│  ├─ main.ts
│  └─ style.css
├─ index.html
├─ package.json
├─ tsconfig.json
└─ vite.config.ts
```

## Cách khởi động

### Phát triển cục bộ

1. Khởi động backend trước (mặc định dùng sqlite, cổng 3601), xem [server/README.md](../server/README.md)
2. Di chuyển vào thư mục `client`, chạy `npm install`
3. Chạy `npm run dev`, sau đó truy cập [http://127.0.0.1:3600](http://127.0.0.1:3600) trên trình duyệt

`vite.config.ts` sẽ chuyển tiếp nguyên trạng `/api` tới `http://127.0.0.1:3601`; nếu địa chỉ backend khác, hãy sửa lại `target`:

```typescript
server: {
    host: '0.0.0.0',
    port: 3600,
    proxy: {
        "/api": {
            target: `[http://127.0.0.1:3601](http://127.0.0.1:3601)`,
            changeOrigin: true,
        }
    },
},
```

### Xây dựng (Build) và triển khai

```bash
npm run build
```

Tệp build nằm trong `dist/`. Cách triển khai được khuyến nghị là sử dụng `Dockerfile` / `docker-compose.yml` ở thư mục gốc: biên dịch frontend trong quá trình build image, sau đó để backend Go trực tiếp phục vụ `dist` (`STATIC_DIR`), không cần cài nginx riêng.

Có thể chạy kiểm tra kiểu dữ liệu (type check) riêng bằng lệnh `npx vue-tsc --noEmit`.