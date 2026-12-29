import {
    createRouter,
    createWebHistory,
    type RouteRecordRaw,
} from "vue-router";

import Home from "../views/Home.vue";
const Detail = () => import("../views/Detail.vue");
const Play = () => import("../views/Play.vue");
const Browse = () => import("../views/Browse.vue");
const Search = () => import("../views/Search.vue");
const Rank = () => import("../views/Rank.vue");
const Topic = () => import("../views/Topic.vue");
const TopicDetail = () => import("../views/TopicDetail.vue");
const Login = () => import("../views/Login.vue");
const AdminLogin = () => import("../views/manage/AdminLogin.vue");
const NotFound = () => import("../views/NotFound.vue");
const UserMedia = () => import("../views/UserMedia.vue");
const UserCenter = () => import("../views/user/UserCenter.vue");
const UserProfile = () => import("../views/user/Profile.vue");
const UserSecurity = () => import("../views/user/Security.vue");

// 管理后台: 按需加载, 前台访问时不下载后台代码
const ManageHome = () => import("../views/manage/ManageHome.vue");
const ManageIndex = () => import("../views/manage/Index.vue");
const Roadmap = () => import("../views/manage/Roadmap.vue");
const CollectManage = () => import("../views/manage/collect/CollectManage.vue");
const FailureRecord = () => import("../views/manage/collect/FailureRecord.vue");
const CronManage = () => import("../views/manage/cron/CronManage.vue");
const Film = () => import("../views/manage/film/Film.vue");
const FilmAdd = () => import("../views/manage/film/FilmAdd.vue");
const FilmClass = () => import("../views/manage/film/FilmClass.vue");
const FileUpload = () => import("../views/manage/file/FileUpload.vue");
const SiteConfig = () => import("../views/manage/system/SiteConfig.vue");
const Banners = () => import("../views/manage/system/Banners.vue");
const TopicManage = () => import("../views/manage/system/TopicManage.vue");
const UserManage = () => import("../views/manage/user/UserManage.vue");
const CommentManage = () => import("../views/manage/comment/CommentManage.vue");
const ToolHits = () => import("../views/manage/tool/ToolHits.vue");
import { getToken, isAdmin } from "../utils/token";
import { setPageTitle } from "../utils/pageTitle";

// 管理后台独立地址, 与前台用户登录/注册分开
export const ADMIN_BASE = "/admin";

const routes: RouteRecordRaw[] = [
    { path: "/", redirect: "/index" },
    { path: "/index", component: Home, meta: { title: "Trang chủ" } },
    { path: "/vod/detail", component: Detail, meta: { title: "Chi tiết phim" } },
    { path: "/vod/play", component: Play, meta: { title: "Phát trực tuyến" } },
    { path: "/vod/type/:pid", component: Browse, meta: { title: "Thư viện phim" } },
    { path: "/search", component: Search, meta: { title: "Tìm kiếm" } },
    { path: "/rank", component: Rank, meta: { title: "Bảng xếp hạng độ phổ biến" } },
    { path: "/topic", component: Topic, meta: { title: "Bộ sưu tập chuyên đề" } },
    { path: "/topic/:id", component: TopicDetail, meta: { title: "Chi tiết chuyên đề" } },
    // 个人中心: 左侧导航统一收纳资料、安全、收藏与观看记录
    {
        path: "/me",
        component: UserCenter,
        meta: { title: "Trung tâm cá nhân", requiresAuth: true },
        children: [
            { path: "", component: UserProfile, meta: { title: "Hồ sơ cá nhân" } },
            { path: "security", component: UserSecurity, meta: { title: "Bảo mật tài khoản" } },
            { path: "favorites", component: UserMedia, meta: { title: "Yêu thích của tôi" } },
            { path: "history", component: UserMedia, meta: { title: "Lịch sử xem" } },
        ]
    },
    // 兼容旧地址
    { path: "/filmDetail", redirect: (to: any) => ({ path: "/vod/detail", query: to.query }) },
    { path: "/filmClassify", redirect: (to: any) => ({ path: `/vod/type/${to.query.Pid ?? 1}`, query: to.query }) },
    { path: "/filmClassifySearch", redirect: (to: any) => ({ path: `/vod/type/${to.query.Pid ?? 1}`, query: to.query }) },
    // 前台用户登录 / 注册
    { path: "/login", component: Login, meta: { title: "Đăng nhập", bare: true } },
    { path: "/register", component: Login, meta: { title: "Đăng ký", bare: true } },
    // 管理后台
    { path: `${ADMIN_BASE}/login`, component: AdminLogin, meta: { title: "Đăng nhập trang quản trị", bare: true } },
    { path: "/manage/:rest(.*)*", redirect: (to: any) => ({ path: `${ADMIN_BASE}/${[].concat(to.params.rest || []).join("/")}`, query: to.query }) },
    {
        path: ADMIN_BASE,
        component: ManageHome,
        redirect: `${ADMIN_BASE}/index`,
        meta: { admin: true },
        children: [
            { path: "index", component: ManageIndex, meta: { title: "Tổng quan quản trị" } },
            { path: "plan", component: Roadmap, meta: { title: "Kế hoạch phát triển" } },
            { path: "collect/index", component: CollectManage, meta: { title: "Thu thập phim" } },
            { path: "collect/record", component: FailureRecord, meta: { title: "Bản ghi thất bại" } },
            { path: "system/webSite", component: SiteConfig, meta: { title: "Cấu hình trang" } },
            { path: "system/banners", component: Banners, meta: { title: "Quản lý banner" } },
            { path: "system/topic", component: TopicManage, meta: { title: "Quản lý chuyên đề" } },
            { path: "user", component: UserManage, meta: { title: "Quản lý người dùng" } },
            { path: "comments", component: CommentManage, meta: { title: "Quản lý bình luận" } },
            { path: "tool/hits", component: ToolHits, meta: { title: "Điều chỉnh độ phổ biến hàng loạt" } },
            { path: "cron/index", component: CronManage, meta: { title: "Tác vụ định kỳ" } },
            { path: "file/upload", component: FileUpload, meta: { title: "Quản lý tệp" } },
            { path: "film", component: Film, meta: { title: "Thông tin phim" } },
            { path: "film/class", component: FilmClass, meta: { title: "Danh mục phim" } },
            { path: "film/add", component: FilmAdd, meta: { title: "Thêm phim" } },
            { path: "film/edit/:mid", component: FilmAdd, meta: { title: "Chỉnh sửa phim" } },
            { path: "film/detail", component: ManageIndex, meta: { title: "Tổng quan quản trị" } },
            { path: "file/gallery", component: FileUpload, meta: { title: "Quản lý tệp" } },
        ]
    },
    { path: `/:pathMatch(.*)*`, component: NotFound, meta: { title: "Không tìm thấy trang" } },
];

const router = createRouter({
    history: createWebHistory(),
    routes,
    scrollBehavior: (to, from, saved) => {
        if (saved) return saved
        // 同一页面只改筛选参数时不回到顶部
        if (to.path === from.path) return false
        return { top: 0 }
    }
});

// 管理后台只允许管理员访问, 未登录或普通用户跳到后台登录页
router.beforeEach((to) => {
    if (to.matched.some((r) => r.meta?.requiresAuth) && !getToken()) {
        return { path: "/login", query: { redirect: to.fullPath } }
    }
    if (to.matched.some((r) => r.meta?.admin) && !isAdmin()) {
        return { path: `${ADMIN_BASE}/login`, query: { redirect: to.fullPath } }
    }
    // 已登录用户再访问前台登录/注册页时回到首页
    if ((to.path === "/login" || to.path === "/register") && getToken()) {
        return { path: String(to.query.redirect || "/") }
    }
});

router.afterEach((to, from, failure) => {
    if (failure) return;
    if (to.path === "/search") {
        const keyword = String(to.query.search ?? "").trim();
        setPageTitle(keyword ? `Tìm kiếm “${keyword}”` : "Tìm kiếm");
    } else if (to.path !== from.path || String(to.query.id ?? "") !== String(from.query.id ?? "")) {
        setPageTitle(String(to.meta.title ?? ""));
    }
});

export { router }
