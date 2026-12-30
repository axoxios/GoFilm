<template>
  <div class="page">
    <UiPageHead title="Thông tin phim">
      <RouterLink to="/admin/film/add" class="ui-btn ui-btn--primary">Thêm phim</RouterLink>
    </UiPageHead>

    <form class="panel admin-filters admin-filters--film" @submit.prevent="searchFilm">
      <UiInput v-model="params.name" icon="search" placeholder="Tìm tên phim" aria-label="Tên phim" clearable />
      <UiSelect v-model="classId" :options="options.class" label-key="name" value-key="id" placeholder="Tất cả danh mục"
        aria-label="Danh mục phim" filterable :empty-value="0" @change="changeClass" />
      <UiSelect v-model="params.year" :options="options.year" label-key="Name" value-key="Value"
        placeholder="Tất cả các năm" aria-label="Năm phát hành" />
      <UiSelect v-model="params.remarks" :options="options.remarks" label-key="Name" value-key="Value"
        placeholder="Tất cả trạng thái cập nhật" aria-label="Trạng thái cập nhật" />
      <div class="admin-filters__actions">
        <UiButton variant="primary" icon="search" native-type="submit">Truy vấn</UiButton>
        <UiButton @click="resetFilter">Đặt lại</UiButton>
      </div>
      <div v-show="advancedOpen" id="film-advanced-filters" class="admin-filters__more">
        <UiSelect v-model="params.plot" :options="options.Plot" label-key="Name" value-key="Value"
          placeholder="Tất cả thể loại" aria-label="Thể loại" filterable />
        <UiSelect v-model="params.area" :options="options.Area" label-key="Name" value-key="Value"
          placeholder="Tất cả khu vực" aria-label="Khu vực" />
        <UiSelect v-model="params.language" :options="options.Language" label-key="Name" value-key="Value"
          placeholder="Tất cả ngôn ngữ" aria-label="Ngôn ngữ" />
        <UiDateRange v-model="dateGroup" />
      </div>
    </form>

    <div class="admin-list-head">
      <span class="admin-list-head__title">Danh sách phim<span class="admin-list-head__count">Tổng {{ page.total }}
          phim</span></span>
      <button class="admin-filter-toggle" type="button" :aria-expanded="advancedOpen"
        aria-controls="film-advanced-filters" @click="advancedOpen = !advancedOpen">
        {{ advancedOpen ? 'Thu gọn bộ lọc' : 'Thêm bộ lọc' }}<span v-if="advancedCount"> ({{ advancedCount }})</span>
      </button>
    </div>
    <div class="film-batch">
      <UiButton size="sm" :disabled="loading || batchLoading || !list.length" @click="togglePageSelection">
        {{ pageSelectionLabel }}</UiButton>
      <template v-if="selectedMids.length">
        <span class="subtle">Đã chọn {{ selectedMids.length }} phim</span>
        <UiButton size="sm" variant="danger" :loading="batchLoading" :disabled="loading" @click="runBatch('delete')">Xoá
          hàng loạt</UiButton>
        <UiButton size="sm" :loading="batchLoading" :disabled="loading" @click="runBatch('reset_hits')">Đặt độ phổ biến
          về 0 hàng loạt</UiButton>
        <UiButton size="sm" variant="primary" :loading="batchLoading" :disabled="loading" @click="runBatch('add_hits')">
          Tăng độ phổ biến +1 hàng loạt</UiButton>
        <UiButton size="sm" :disabled="batchLoading" @click="selectedMids = []">Huỷ chọn</UiButton>
      </template>
    </div>
    <UiTable :columns="columns" :data="list" row-key="ID" :loading="loading"
      :max-height="advancedOpen ? 'calc(100vh - 390px)' : 'calc(100vh - 300px)'"
      empty-text="Không có phim nào phù hợp với điều kiện lọc">
      <template #cell-select="{ row }">
        <input type="checkbox" :checked="selectedMids.includes(String(row.mid))" :disabled="loading || batchLoading"
          :aria-label="`Chọn phim ${row.name}`" @change="toggleRowSelection(row.mid)" />
      </template>
      <template #cell-index="{ index }">
        <span class="admin-mono subtle">{{ serialNum(index) }}</span>
      </template>
      <template #cell-mid="{ row }">
        <span class="admin-mono">{{ row.mid }}</span>
      </template>
      <template #cell-name="{ row }">
        <span class="film-name line-1" :title="row.name">{{ row.name }}</span>
      </template>
      <template #cell-cName="{ row }">
        <UiTag>{{ row.cName || 'Chưa có' }}</UiTag>
      </template>
      <template #cell-year="{ row }">
        {{ row.year > 0 ? row.year : 'Không rõ' }}
      </template>
      <template #cell-score="{ row }">
        <span :class="{ subtle: !row.score }">{{ row.score > 0 ? row.score : 'Chưa có' }}</span>
      </template>
      <template #cell-hits="{ row }">
        <span class="admin-mono">{{ row.hits }}</span>
      </template>
      <template #cell-remarks="{ row }">
        <UiTag :type="remarkTagType(row.remarks)">{{ String(row.remarks ?? '').trim() || '—' }}</UiTag>
      </template>
      <template #cell-updateStamp="{ row }">
        <span class="admin-mono">{{ fmt.dateFormat(row.updateStamp * 1000) }}</span>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="edit" title="Chỉnh sửa phim" @click="editFilm(row.mid)"><span
              class="admin-action-label">Chỉnh sửa</span></UiButton>
          <UiButton circle size="sm" icon="external" title="Xem ở trang người dùng" @click="viewFilm(row.mid)"><span
              class="admin-action-label">Xem</span></UiButton>
          <UiButton circle size="sm" variant="success" icon="refresh" title="Thu thập lại" @click="updateFilm(row.mid)">
            <span class="admin-action-label">Thu thập lại</span></UiButton>
          <UiButton circle size="sm" variant="danger" icon="delete" title="Xoá" @click="delFilm(row)"><span
              class="admin-action-label">Xoá</span></UiButton>
        </span>
      </template>
    </UiTable>

    <div class="admin-toolbar">
      <span />
      <UiPagination v-model:current="page.current" v-model:page-size="page.pageSize" :total="page.total"
        :page-sizes="[10, 20, 50, 100, 500]" jumper @change="getFilmPage" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ApiGet, ApiPost } from '@/utils/request'
import { fmt } from '@/utils/format'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiDateRange, UiInput, UiPageHead, UiPagination, UiSelect, UiTable, UiTag } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'select', label: 'Chọn', width: '60px', align: 'center' },
  { key: 'index', label: 'Số thứ tự' },
  { key: 'mid', label: 'ID phim', align: 'center' },
  { key: 'name', label: 'Tên phim', minWidth: '180px' },
  { key: 'cName', label: 'Danh mục thuộc về', align: 'center' },
  { key: 'year', label: 'Năm', align: 'center' },
  { key: 'score', label: 'Điểm đánh giá', align: 'center', sortable: true },
  { key: 'hits', label: 'Độ phổ biến', align: 'center', sortable: true },
  { key: 'remarks', label: 'Trạng thái cập nhật', align: 'center' },
  { key: 'updateStamp', label: 'Thời gian cập nhật', align: 'center', sortable: true },
  { key: 'actions', label: 'Thao tác', align: 'center' },
]

const blankParams = () => ({
  name: '', pid: 0, cid: 0, plot: '', area: '', language: '', year: '', remarks: '', beginTime: '', endTime: '',
})

const loading = ref(false)
const list = ref<any[]>([])
const page = reactive({ current: 1, pageCount: 0, pageSize: 10, total: 0 })
const params = reactive(blankParams())
const dateGroup = ref<string[]>([])
const advancedOpen = ref(false)
const advancedCount = computed(() => [params.plot, params.area, params.language, dateGroup.value.some(Boolean)].filter(Boolean).length)
const classId = ref(0)
const options = reactive<Record<string, any[]>>({ class: [], Plot: [], Area: [], Language: [], year: [], remarks: [] })
let tags: Record<string, any> = {}

const changeClass = (value: any) => {
  const c = options.class.find((item) => item.id == value)
  if (!c) {
    params.pid = 0
    params.cid = 0
    return
  }
  const prevPid = params.pid
  if (c.pid <= 0) {
    params.pid = c.id
    params.cid = 0
  } else {
    params.pid = c.pid
    params.cid = c.id
  }
  if (params.pid === prevPid) return
  const t = tags[String(params.pid)]
  options.Plot = t?.Plot || []
  options.Area = t?.Area || []
  options.Language = t?.Language || []
  params.plot = ''
  params.area = ''
  params.language = ''
}

const EMPTY_REMARKS = new Set(['-', '—', '–', 'n/a', 'na', 'none', 'null', 'unknown', 'không rõ', '?'])

const UPCOMING_KEYWORDS = [
  'trailer', 'teaser', 'preview', 'sắp chiếu', 'sắp ra mắt', 'chưa chiếu',
  'coming soon', 'upcoming', 'tba', 'tbd',
]

const ONGOING_KEYWORDS = [
  'chưa hoàn thành', 'chưa hoàn tất', 'chưa full', 'chưa kết thúc',
  'chưa xong', 'chưa ra', 'không hoàn thành',
  'đang cập nhật', 'đang chiếu', 'đang ra', 'cập nhật', 'chờ cập nhật',
  'incomplete', 'unfinished', 'uncompleted',
  'not completed', 'not complete', 'not finished',
  'ongoing', 'updating', 'update to', 'in progress',
  'ending soon', 'airing', 'on air', 'to be continued', 'tbc',
]

// Dùng ranh giới thủ công vì \b trong JS không hỗ trợ chữ cái tiếng Việt có dấu
const BOUNDARY_START = '(?:^|[\\s([{\\-–—:,;|/])'
const BOUNDARY_END = '(?=$|[\\s)\\]}\\-–—:,;|/])'

const STRONG_COMPLETED_RE = new RegExp(
  `${BOUNDARY_START}(?:hoàn thành|đã hoàn thành|hoàn tất|đã hoàn tất|trọn bộ|full bộ|đã kết thúc|kết thúc|chính thức kết thúc|tập cuối|hết|xong|đã xong|completed|complete|finished|ended|the end|end|done|final episode|series finale|season finale|finale|final|full season|full series|all episodes|complete series|complete season)${BOUNDARY_END}`,
  'i',
)
const QUALITY_COMPLETED_RE = new RegExp(
  `${BOUNDARY_START}(?:full hd|fullhd|full|hd|fhd|uhd|sd|hdcam|hdts|cam|ts|tc|scr|dvdrip|hdrip|webrip|web-dl|webdl|blu-ray|bluray|remux|2k|4k|hdr|1080p|720p|480p|360p)${BOUNDARY_END}`,
  'i',
)
const EPISODE_MARKER_RE = new RegExp(
  `${BOUNDARY_START}(?:(?:tập|episode|ep\\.?|chap|chương)(?=\\s*\\d|${BOUNDARY_END})|s\\d{1,2}e\\d{1,3}${BOUNDARY_END})`,
  'i',
)
const EPISODE_RATIO_RE = /(?:^|[\s([{\-:])(\d{1,4})\s*\/\s*(\d{1,4})(?=$|[\s)\]}\-,;])/
const DATE_PREFIX_RE = /(?:ngày|chiếu|phát sóng|release|air)\s*$/i

const remarkTagType = (remarks: unknown): 'success' | 'warning' | undefined => {
  const v = String(remarks ?? '').trim().replace(/\s+/g, ' ').toLowerCase()
  if (!v || EMPTY_REMARKS.has(v)) return undefined
  if (UPCOMING_KEYWORDS.some((k) => v.includes(k))) return undefined
  if (ONGOING_KEYWORDS.some((k) => v.includes(k))) return 'warning'
  if (STRONG_COMPLETED_RE.test(v)) return 'success'

  const ratioMatch = v.match(EPISODE_RATIO_RE)
  if (ratioMatch) {
    const startIdx = ratioMatch.index ?? 0
    const before = v.slice(Math.max(0, startIdx - 16), startIdx)
    const cur = Number(ratioMatch[1])
    const total = Number(ratioMatch[2])
    const looksLikeYearRange = cur >= 1900 && total >= 1900 && Math.abs(total - cur) <= 2
    if (!DATE_PREFIX_RE.test(before) && !looksLikeYearRange && total > 0) {
      if (cur > 0 && cur === total) return 'success'
      if (cur < total) return 'warning'
    }
  }

  if (EPISODE_MARKER_RE.test(v)) return 'warning'
  if (QUALITY_COMPLETED_RE.test(v)) return 'success'
  return undefined
}

const serialNum = (index: number) => (page.current - 1) * page.pageSize + index + 1

const selectedMids = ref<string[]>([])
const batchLoading = ref(false)
const pageSelectionLabel = computed(() => list.value.length && selectedMids.value.length === list.value.length ? 'Huỷ chọn tất cả trang này' : 'Chọn tất cả trang này')
const toggleRowSelection = (mid: string) => {
  const id = String(mid)
  selectedMids.value = selectedMids.value.includes(id) ? selectedMids.value.filter((value) => value !== id) : [...selectedMids.value, id]
}
const togglePageSelection = () => {
  selectedMids.value = selectedMids.value.length === list.value.length ? [] : list.value.map((row) => String(row.mid))
}
const runBatch = async (action: 'delete' | 'reset_hits' | 'add_hits') => {
  if (batchLoading.value || loading.value || !selectedMids.value.length) return
  const mids = [...selectedMids.value]
  const label = { delete: 'Xoá', reset_hits: 'đặt độ phổ biến về 0', add_hits: 'tăng độ phổ biến +1' }[action]
  if (!(await confirm({ title: `${label} hàng loạt`, message: `Xác nhận thực thi ${label} đối với ${mids.length} phim đã chọn?`, danger: action !== 'add_hits', confirmText: 'Thực thi' }))) return
  if (batchLoading.value) return
  batchLoading.value = true
  try {
    const resp: any = await ApiPost('/manage/film/batch', { mids, action })
    if (toast.result(resp, 'Hoàn tất thao tác hàng loạt')) {
      if (action === 'delete' && mids.length === list.value.length && page.current > 1) page.current--
      getFilmPage()
    }
  } catch {
  } finally {
    batchLoading.value = false
  }
}

const getFilmPage = () => {
  selectedMids.value = []
  loading.value = true
  ApiGet('/manage/film/search/list', { ...params, current: page.current, pageSize: page.pageSize }).then((resp: any) => {
    if (resp.code === 0) {
      list.value = resp.data.list || []
      Object.assign(page, resp.data.params.paging)
      const o = resp.data.options || {}
      options.class = o.class || []
      options.remarks = o.remarks || []
      options.year = o.year || []
      tags = o.tags || {}
    } else {
      toast.error(resp.msg)
    }
  }).finally(() => (loading.value = false))
}

const searchFilm = () => {
  const [begin = '', end = ''] = dateGroup.value
  params.beginTime = begin
  params.endTime = end
  page.current = 1
  getFilmPage()
}

const resetFilter = () => {
  Object.assign(params, blankParams())
  classId.value = 0
  dateGroup.value = []
  options.Plot = []
  options.Area = []
  options.Language = []
  page.current = 1
  getFilmPage()
}

const router = useRouter()
const editFilm = (mid: string) => router.push(`/admin/film/edit/${encodeURIComponent(mid)}`)
const viewFilm = (mid: string) => window.open(`/vod/detail?id=${encodeURIComponent(mid)}`, '_blank', 'noopener')

const updateFilm = (mid: string) => {
  ApiGet('/manage/spider/update/single', { ids: mid }).then((resp: any) => toast.result(resp))
}

const delFilm = async (row: any) => {
  if (!(await confirm({ title: 'Xoá phim', message: `Xác nhận xoá phim “${row.name}”?`, danger: true, confirmText: 'Xoá' }))) return
  ApiGet('/manage/film/search/del', { id: row.ID }).then((resp: any) => {
    if (toast.result(resp)) getFilmPage()
  })
}

onMounted(getFilmPage)
</script>

<style scoped>
.film-batch {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .5rem;
  margin-bottom: .75rem;
}

input[type="checkbox"] {
  accent-color: var(--accent);
  width: 16px;
  height: 16px;
  cursor: pointer;
}

.film-name {
  max-width: 260px;
  font-weight: 500;
  color: var(--fg);
}
</style>
