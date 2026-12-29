<template>
  <div class="page">
    <UiPageHead eyebrow="Tổng quan" :title="`${site.siteName || 'GoFilm'} Tổng quan quản trị`"
                :desc="site.state === false ? 'Trang web hiện đang đóng, khách truy cập sẽ thấy thông báo bảo trì' : 'Trang web đang hoạt động'">
      <UiButton icon="refresh" :loading="loading" @click="load">Làm mới</UiButton>
      <a class="ui-btn" href="/" target="_blank" rel="noopener">Truy cập trang người dùng</a>
    </UiPageHead>

    <section class="stats">
      <RouterLink v-for="s in stats" :key="s.label" :to="s.to" class="panel stat">
        <span class="stat__icon"><UiIcon :name="s.icon" :size="18"/></span>
        <span class="stat__label">{{ s.label }}</span>
        <strong class="stat__value">{{ s.value ?? '—' }}</strong>
        <span class="stat__sub">{{ s.sub }}</span>
      </RouterLink>
    </section>

    <div class="grid">
      <section class="panel block">
        <header class="block__head">
          <h2 class="block__title">Trang thu thập</h2>
          <RouterLink class="block__more" to="/admin/collect/index">Quản trị →</RouterLink>
        </header>
        <ul v-if="sites.length" class="rows">
          <li v-for="s in sites" :key="s.id" class="rows__item">
            <span class="dot" :class="{ 'is-on': s.state }"/>
            <span class="rows__main line-1">{{ s.name }}</span>
            <UiTag :type="s.grade == 0 ? 'accent' : 'default'">{{ s.grade == 0 ? 'Trang chính' : 'Trang phụ' }}</UiTag>
          </li>
        </ul>
        <p v-else class="block__empty">Chưa có trang thu thập nào, hãy vào “Thu thập phim” để thêm một trang chính trước</p>
      </section>

      <section class="panel block">
        <header class="block__head">
          <h2 class="block__title">Tác vụ định kỳ</h2>
          <RouterLink class="block__more" to="/admin/cron/index">Quản trị →</RouterLink>
        </header>
        <ul v-if="tasks.length" class="rows">
          <li v-for="t in tasks" :key="t.id" class="rows__item">
            <span class="dot" :class="{ 'is-on': t.state }"/>
            <span class="rows__main line-1">{{ t.remark || t.id }}</span>
            <span class="rows__meta admin-mono subtle">{{ t.state ? (t.next && !t.next.startsWith('0001-') ? t.next : '—') : 'Đã tắt' }}</span>
          </li>
        </ul>
        <p v-else class="block__empty">Chưa có tác vụ định kỳ</p>
      </section>

      <section class="panel block">
        <header class="block__head">
          <h2 class="block__title">Lối tắt</h2>
        </header>
        <div class="shortcuts">
          <RouterLink v-for="q in shortcuts" :key="q.to" :to="q.to" class="shortcut">
            <UiIcon :name="q.icon" :size="16"/>
            {{ q.label }}
          </RouterLink>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ApiGet } from '@/utils/request'
import { UiButton, UiIcon, UiPageHead, UiTag } from '@/components/ui'

/*
  后台首页: 只调用现有的列表接口汇总数量, 不新增后端接口
*/
const loading = ref(false)
const site = ref<Record<string, any>>({})
const sites = ref<any[]>([])
const tasks = ref<any[]>([])
const counts = reactive<Record<string, number | undefined>>({
  films: undefined, failures: undefined, banners: undefined, topics: undefined,
})

const stats = computed(() => [
  { label: 'Tổng số phim', value: counts.films, sub: 'Đã lưu vào kho, có thể tìm kiếm', icon: 'film', to: '/admin/film' },
  {
    label: 'Trang thu thập',
    value: sites.value.length,
    sub: `${sites.value.filter((s) => s.state).length} đã bật`,
    icon: 'database',
    to: '/admin/collect/index',
  },
  { label: 'Bản ghi chờ thử lại', value: counts.failures, sub: 'Thu thập thất bại, chờ xử lý', icon: 'warning', to: '/admin/collect/record' },
  { label: 'Banner trang chủ', value: counts.banners, sub: `Bộ sưu tập chuyên đề: ${counts.topics ?? '—'}`, icon: 'image', to: '/admin/system/banners' },
])

const shortcuts = [
  { label: 'Thu thập một chạm', to: '/admin/collect/index', icon: 'send' },
  { label: 'Thêm phim', to: '/admin/film/add', icon: 'plus' },
  { label: 'Cấu hình trang', to: '/admin/system/webSite', icon: 'edit' },
  { label: 'Bộ sưu tập chuyên đề', to: '/admin/system/topic', icon: 'layers' },
  { label: 'Tải hình ảnh lên', to: '/admin/file/upload', icon: 'upload' },
  { label: 'Kế hoạch phát triển', to: '/admin/plan', icon: 'clock' },
]

const ok = (resp: any) => resp?.code === 0

const load = () => {
  loading.value = true
  Promise.allSettled([
    ApiGet('/manage/config/basic').then((r: any) => ok(r) && (site.value = r.data || {})),
    ApiGet('/manage/collect/list').then((r: any) => (sites.value = ok(r) ? r.data || [] : [])),
    ApiGet('/manage/cron/list').then((r: any) => (tasks.value = ok(r) ? r.data || [] : [])),
    ApiGet('/manage/film/search/list', { current: 1, pageSize: 1 })
        .then((r: any) => (counts.films = ok(r) ? r.data?.params?.paging?.total ?? 0 : undefined)),
    ApiGet('/manage/collect/record/list', { current: 1, pageSize: 1, status: 1 })
        .then((r: any) => (counts.failures = ok(r) ? r.data?.params?.paging?.total ?? 0 : undefined)),
    ApiGet('/manage/banner/list').then((r: any) => (counts.banners = ok(r) ? (r.data || []).length : undefined)),
    ApiGet('/manage/topic/list').then((r: any) => (counts.topics = ok(r) ? (r.data || []).length : undefined)),
  ]).finally(() => (loading.value = false))
}

onMounted(load)
</script>

<style scoped>
.stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
}

.stat {
  display: grid;
  grid-template-columns: auto 1fr;
  grid-template-areas: "icon label" "value value" "sub sub";
  align-items: center;
  gap: .35rem .6rem;
  padding: 1.1rem 1.2rem;
  color: var(--fg);
  transition: border-color .18s var(--ease), transform .18s var(--ease);
}

.stat:hover {
  color: var(--fg);
  border-color: rgb(var(--glow-rgb) / .55);
  transform: translateY(-2px);
}

.stat__icon {
  grid-area: icon;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 10px;
  color: var(--accent);
  background: rgb(var(--glow-rgb) / .14);
}

.stat__label {
  grid-area: label;
  font-size: 13px;
  color: var(--fg-subtle);
}

.stat__value {
  grid-area: value;
  margin-top: .35rem;
  font-family: var(--font-display);
  font-size: 30px;
  font-weight: 600;
  line-height: 1.1;
}

.stat__sub {
  grid-area: sub;
  font-size: 12px;
  color: var(--fg-faint);
}

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 1rem;
  margin-top: 1rem;
}

.block {
  padding: 1.1rem 1.2rem;
}

.block__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: .75rem;
}

.block__title {
  font-family: var(--font-display);
  font-size: 16px;
  font-weight: 600;
}

.block__more {
  font-size: 12.5px;
  color: var(--fg-subtle);
}

.block__empty {
  padding: 1rem 0;
  font-size: 13px;
  color: var(--fg-faint);
}

.rows__item {
  display: flex;
  align-items: center;
  gap: .6rem;
  padding: .55rem 0;
  font-size: 13.5px;
  border-top: 1px solid var(--line);
}

.rows__item:first-child {
  border-top: none;
}

.rows__main {
  flex: 1 1 auto;
  min-width: 0;
  color: var(--fg);
}

.rows__meta {
  flex: 0 0 auto;
  white-space: nowrap;
}

.dot {
  flex: 0 0 auto;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--surface-3);
}

.dot.is-on {
  background: var(--success);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--success) 18%, transparent);
}

.shortcuts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: .5rem;
}

.shortcut {
  display: flex;
  align-items: center;
  gap: .5rem;
  padding: .65rem .8rem;
  font-size: 13.5px;
  color: var(--fg-muted);
  border-radius: var(--r-sm);
  background: var(--surface);
  transition: background-color .18s var(--ease), color .18s var(--ease);
}

.shortcut:hover {
  color: var(--accent);
  background: var(--surface-2);
}
</style>
