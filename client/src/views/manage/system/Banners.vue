<template>
  <div class="page">
    <UiPageHead eyebrow="Banner" title="Quản lý banner"
      desc="Banner trình chiếu Hero ở trang chủ, hiển thị theo điểm sắp xếp từ cao xuống thấp, sau khi sửa cần xoá bộ nhớ đệm trang chủ mới có hiệu lực ngay">
      <UiButton variant="primary" icon="plus" @click="openAdd">Thêm banner</UiButton>
      <UiButton icon="box" @click="clearCache">Xoá bộ nhớ đệm trang chủ</UiButton>
    </UiPageHead>

    <UiTable :columns="columns" :data="banners" row-key="id" :loading="loading" empty-text="Chưa có banner">
      <template #cell-name="{ row }">
        <div class="bn-name">
          <strong>{{ row.name }}</strong>
          <span class="admin-mono subtle">MID {{ row.mid || 'Chưa liên kết' }}</span>
        </div>
      </template>
      <template #cell-cName="{ row }">
        <UiTag>{{ row.cName || '—' }}</UiTag>
      </template>
      <template #cell-poster="{ row }">
        <img v-if="row.poster" class="admin-thumb bn-poster" :src="row.poster" alt="" loading="lazy"
          @click="Preview([row.poster])" />
        <span v-else class="subtle">—</span>
      </template>
      <template #cell-picture="{ row }">
        <img v-if="row.picture" class="admin-thumb bn-cover" :src="row.picture" alt="" loading="lazy"
          @click="Preview([row.picture])" />
        <span v-else class="subtle">—</span>
      </template>
      <template #cell-sort="{ row }">
        <span class="admin-mono">{{ row.sort }}</span>
      </template>
      <template #cell-remark="{ row }">
        <UiTag :type="remarkTagType(row.remark)">{{ String(row.remark ?? '').trim() || '—' }}</UiTag>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="edit" title="Chỉnh sửa" @click="openEdit(row)" />
          <UiButton circle size="sm" variant="danger" icon="delete" title="Xoá" @click="delBanner(row)" />
        </span>
      </template>
    </UiTable>

    <UiDialog v-model="dialog.open" :title="dialog.isEdit ? 'Sửa thông tin banner' : 'Thêm banner'" width="720px">
      <div class="bind">
        <UiField label="Liên kết phim"
          hint="Nhập tên phim để tìm, sau khi chọn nhấn “Đưa thông tin phim vào” để ghi đè tên, danh mục, ảnh bìa, năm và trạng thái bên dưới">
          <div class="admin-inline">
            <UiSelect v-model="filmId" :options="filmOptions" label-key="name" value-key="id" remote clearable
              :loading="searching" placeholder="Nhập tên phim để tìm" :empty-value="''" @search="searchFilm"
              @change="pickFilm" />
            <UiButton :disabled="!film" icon="link" @click="applyFilm">Đưa thông tin phim vào</UiButton>
          </div>
        </UiField>
        <div v-if="film" class="film-card">
          <img class="film-card__cover" :src="film.picture" alt="" />
          <div class="film-card__body">
            <h4 class="film-card__title">{{ film.name }}</h4>
            <p class="film-card__meta">
              <UiTag type="accent">{{ film.cName }}</UiTag>
              <span>{{ film.year }}</span>
              <span>{{ film.area }}</span>
              <span>{{ film.remarks }}</span>
            </p>
            <p class="line-1"><em>Đạo diễn</em>{{ film.director || '—' }}</p>
            <p class="line-1"><em>Diễn viên chính</em>{{ film.actor || '—' }}</p>
            <p class="line-2"><em>Nội dung</em>{{ String(film.blurb || '').replaceAll('　　', '') }}</p>
          </div>
        </div>
      </div>

      <div class="admin-form">
        <UiField label="ID phim">
          <UiInput v-model="banner.mid" number placeholder="ID duy nhất của phim" />
        </UiField>
        <UiField label="Tên phim">
          <UiInput v-model="banner.name" placeholder="Tên phim" />
        </UiField>
        <UiField label="Danh mục phim">
          <UiInput v-model="banner.cName" placeholder="Danh mục của phim" />
        </UiField>
        <UiField label="Trạng thái cập nhật">
          <UiInput v-model="banner.remark" placeholder="Ví dụ: Đã hoàn thành" />
        </UiField>
        <UiField label="Banner ngang" class="is-full" hint="Ảnh nền lớn Hero, khuyến nghị khổ ngang">
          <div class="admin-inline">
            <UiInput v-model="banner.poster" placeholder="URL truy cập banner" clearable />
            <UiUpload :loading="uploading === 'poster'" @file="(f) => onUpload(f, 'poster')" />
          </div>
        </UiField>
        <UiField label="Ảnh bìa dọc" class="is-full">
          <div class="admin-inline">
            <UiInput v-model="banner.picture" placeholder="URL truy cập ảnh bìa" clearable />
            <UiUpload :loading="uploading === 'picture'" @file="(f) => onUpload(f, 'picture')" />
          </div>
        </UiField>
        <UiField label="Năm phát hành">
          <UiNumber v-model="banner.year" :min="0" :max="2100" />
        </UiField>
        <UiField label="Điểm sắp xếp" hint="-100 ~ 100, càng lớn càng ở phía trước">
          <UiNumber v-model="banner.sort" :min="-100" :max="100" />
        </UiField>
      </div>

      <template #footer>
        <UiButton @click="dialog.open = false">Huỷ</UiButton>
        <UiButton variant="primary" :loading="dialog.saving" @click="save">{{ dialog.isEdit ? 'Lưu' : 'Xác nhận thêm' }}
        </UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { uploadImage } from '@/utils/upload'
import { Preview } from '@/utils/preview'
import {
  UiButton, UiDialog, UiField, UiInput, UiNumber, UiPageHead, UiSelect, UiTable, UiTag, UiUpload,
} from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'name', label: 'Phim', minWidth: '160px' },
  { key: 'cName', label: 'Danh mục', align: 'center' },
  { key: 'year', label: 'Năm', align: 'center' },
  { key: 'poster', label: 'Banner ngang', align: 'center' },
  { key: 'picture', label: 'Ảnh bìa', align: 'center' },
  { key: 'sort', label: 'Sắp xếp', align: 'center', sortable: true },
  { key: 'remark', label: 'Trạng thái phát hành', align: 'center' },
  { key: 'actions', label: 'Thao tác', align: 'center' },
]

const blankBanner = () => ({ id: '', mid: 0 as number | string, name: '', cName: '', poster: '', picture: '', year: 0, remark: '', sort: 0 })

const loading = ref(false)
const banners = ref<any[]>([])
const banner = ref(blankBanner())
const dialog = reactive({ open: false, isEdit: false, saving: false })
const uploading = ref<'' | 'poster' | 'picture'>('')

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

const getBanners = () => {
  loading.value = true
  ApiGet('/manage/banner/list').then((resp: any) => {
    if (resp.code === 0) banners.value = resp.data || []
    else toast.error(resp.msg)
  }).finally(() => (loading.value = false))
}

const resetBind = () => {
  filmId.value = ''
  film.value = null
  filmOptions.value = []
}

const openAdd = () => {
  banner.value = blankBanner()
  resetBind()
  dialog.isEdit = false
  dialog.open = true
}

const openEdit = (row: any) => {
  banner.value = { ...blankBanner(), ...row }
  resetBind()
  dialog.isEdit = true
  dialog.open = true
}

const save = () => {
  const b = banner.value
  if (!b.name.trim()) return toast.error('Tên phim không được để trống')
  const mid = String(b.mid || '0').trim()
  if (!/^\d+$/.test(mid) || BigInt(mid) > 9223372036854775807n) return toast.error('Định dạng ID phim không hợp lệ')
  const payload = { ...b, mid }
  const url = dialog.isEdit ? '/manage/banner/update' : '/manage/banner/add'
  dialog.saving = true
  ApiPost(url, payload).then((resp: any) => {
    if (toast.result(resp)) {
      dialog.open = false
      getBanners()
    }
  }).finally(() => (dialog.saving = false))
}

const delBanner = async (row: any) => {
  if (!(await confirm({ title: 'Xoá banner', message: `Xác nhận xoá banner của “${row.name}”?`, danger: true, confirmText: 'Xoá' }))) return
  ApiGet('/manage/banner/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp)) getBanners()
  })
}

const clearCache = () => {
  ApiGet('/cache/del').then((resp: any) => toast.result(resp))
}

const onUpload = async (file: File, field: 'poster' | 'picture') => {
  uploading.value = field
  const url = await uploadImage(file)
  uploading.value = ''
  if (url) banner.value[field] = url
}

const filmId = ref<any>('')
const film = ref<any>(null)
const filmOptions = ref<any[]>([])
const searching = ref(false)
let searchSeq = 0

const searchFilm = (keyword: string) => {
  if (!keyword) {
    filmOptions.value = []
    return
  }
  const seq = ++searchSeq
  searching.value = true
  ApiGet('/searchFilm', { keyword, current: 1 }).then((resp: any) => {
    if (seq !== searchSeq) return
    filmOptions.value = resp.code === 0 ? resp.data?.list || [] : []
  }).finally(() => {
    if (seq === searchSeq) searching.value = false
  })
}

const pickFilm = (id: any) => {
  film.value = filmOptions.value.find((f) => f.id === id) || null
}

const applyFilm = () => {
  const f = film.value
  if (!f) return
  Object.assign(banner.value, {
    mid: f.id,
    name: f.name,
    cName: f.cName,
    picture: f.picture,
    year: parseInt(f.year) || 0,
    remark: f.remarks,
  })
  toast.success('Đã đưa thông tin phim vào, lưu lại để có hiệu lực')
}

onMounted(getBanners)
</script>

<style scoped>
.bn-name {
  display: flex;
  flex-direction: column;
  gap: .15rem;
}

.bn-name strong {
  font-weight: 600;
  color: var(--fg);
}

.bn-poster {
  width: 132px;
  height: 60px;
  margin: 0 auto;
}

.bn-cover {
  width: 45px;
  height: 60px;
  margin: 0 auto;
}

.bind {
  margin-bottom: 1.25rem;
  padding-bottom: 1.25rem;
  border-bottom: 1px dashed var(--line-strong);
}

.film-card {
  display: flex;
  gap: 1rem;
  margin-top: .9rem;
  padding: .85rem;
  border-radius: var(--r-md);
  background: var(--surface);
}

.film-card__cover {
  flex: 0 0 auto;
  width: 96px;
  height: 128px;
  object-fit: cover;
  border-radius: var(--r-sm);
  background: var(--surface-2);
}

.film-card__body {
  display: flex;
  flex-direction: column;
  gap: .3rem;
  min-width: 0;
  font-size: 13px;
  color: var(--fg-muted);
}

.film-card__title {
  font-family: var(--font-display);
  font-size: 16px;
  font-weight: 600;
  color: var(--fg);
}

.film-card__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .6rem;
  color: var(--fg-subtle);
}

.film-card__body em {
  margin-right: .5rem;
  font-style: normal;
  font-weight: 600;
  color: var(--fg-subtle);
}
</style>
