<template>
  <div class="page">
    <UiPageHead eyebrow="Bình luận" title="Quản lý bình luận" desc="Tìm bình luận theo nội dung, tác giả, phim và tập. Bình luận hiện được công khai trực tiếp, xoá rồi không thể khôi phục.">
      <UiButton icon="warning" @click="showReports">Xem báo lỗi phát</UiButton>
    </UiPageHead>
    <form class="panel admin-filters" @submit.prevent="search">
      <UiInput v-model="filters.keyword" prefix="Nội dung bình luận" placeholder="Tìm theo từ khoá" clearable/>
      <UiInput v-model="filters.userId" prefix="ID người dùng" placeholder="Tất cả người dùng" clearable/>
      <UiInput v-model="filters.mid" prefix="ID phim" placeholder="Tất cả phim" clearable/>
      <UiInput v-model="filters.episode" prefix="Số thứ tự tập" placeholder="Bắt đầu từ 1, để trống là tất cả" clearable/>
      <div class="admin-filters__actions">
        <UiButton variant="primary" icon="search" native-type="submit">Truy vấn</UiButton>
        <UiButton @click="reset">Đặt lại</UiButton>
      </div>
    </form>
    <p v-if="failed" class="subtle" role="alert">Tải danh sách bình luận thất bại, vui lòng truy vấn lại.</p>
    <UiTable :columns="columns" :data="list" row-key="id" :loading="loading" empty-text="Không có bình luận nào phù hợp">
      <template #cell-author="{ row }">
        <span>{{ row.nickName || row.userName || 'Người dùng đã bị xoá' }}</span>
        <div class="subtle">{{ row.userName || '—' }} · ID {{ row.userId }}</div>
      </template>
      <template #cell-movie="{ row }">
        <RouterLink :to="{ path: '/vod/detail', query: { id: row.mid } }" target="_blank" rel="noopener">{{ row.movieName || 'Phim đã bị gỡ xuống' }}</RouterLink>
        <div class="subtle">ID {{ row.mid }} · Tập {{ row.episode + 1 }}</div>
      </template>
      <template #cell-content="{ row }"><p class="comment-content">{{ row.content }}</p></template>
      <template #cell-createdAt="{ row }">{{ dateText(row.createdAt) }}</template>
      <template #cell-actions="{ row }">
        <UiButton size="sm" variant="danger" icon="delete" :disabled="busy !== null" :loading="busy === row.id" @click="remove(row)">Xoá</UiButton>
      </template>
    </UiTable>
    <div class="admin-toolbar">
      <span class="subtle">Thao tác xoá được máy chủ xác thực quyền quản trị viên</span>
      <UiPagination v-model:current="page.current" v-model:page-size="page.pageSize" :total="page.total"
                    :page-sizes="[10, 20, 50]" jumper @change="load"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { listManagedComments, deleteManagedComment } from '@/api/communityManage'
import type { ManagedComment } from '@/api/communityManage'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiInput, UiPageHead, UiPagination, UiTable } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'id', label: 'ID', width: '64px' },
  { key: 'author', label: 'Tác giả', minWidth: '150px' },
  { key: 'movie', label: 'Phim / Tập', minWidth: '180px' },
  { key: 'content', label: 'Nội dung bình luận', minWidth: '260px' },
  { key: 'createdAt', label: 'Thời gian đăng', minWidth: '170px' },
  { key: 'actions', label: 'Thao tác', align: 'center' },
]
const filters = reactive({ keyword: '', userId: '', mid: '', episode: '' })
let applied: { keyword: string; userId?: number; mid?: string; episode?: number } = { keyword: '' }
const page = reactive({ current: 1, pageSize: 10, total: 0, pageCount: 0 })
const list = ref<ManagedComment[]>([])
const loading = ref(false)
const failed = ref(false)
const busy = ref<number | null>(null)
let sequence = 0
const dateText = (value: string) => value ? new Date(value).toLocaleString('vi-VN', { timeZone: 'Asia/Ho_Chi_Minh', hour12: false }) : '—'

const load = async () => {
  const seq = ++sequence
  loading.value = true
  failed.value = false
  try {
    const resp = await listManagedComments({ ...applied, current: page.current, pageSize: page.pageSize })
    if (seq !== sequence) return
    if (resp.code !== 0) {
      toast.error(resp.msg || 'Tải danh sách bình luận thất bại')
      failed.value = true
      list.value = []
      page.total = 0
      return
    }
    Object.assign(page, resp.data.paging)
    if (page.current > Math.max(1, page.pageCount)) {
      page.current = Math.max(1, page.pageCount)
      return await load()
    }
    list.value = resp.data.list || []
  } catch {
    if (seq === sequence) {
      failed.value = true
      list.value = []
      page.total = 0
    }
  } finally {
    if (seq === sequence) loading.value = false
  }
}
const search = () => {
  const mid = filters.mid.trim()
  if (mid && (!/^\d+$/.test(mid) || BigInt(mid) < 1n || BigInt(mid) > 9223372036854775807n)) {
    toast.error('ID phim phải là số nguyên dương hợp lệ, hoặc để trống')
    return
  }
  for (const value of [filters.userId, filters.episode]) {
    if (value.trim() !== '' && (!/^\d+$/.test(value.trim()) || !Number.isSafeInteger(Number(value)) || Number(value) < 1)) {
      toast.error('ID người dùng, ID phim và số thứ tự tập phải là số nguyên dương, hoặc để trống')
      return
    }
  }
  applied = {
    keyword: filters.keyword.trim(),
    userId: filters.userId.trim() ? Number(filters.userId) : undefined,
    mid: mid || undefined,
    // 后端沿用零基集数索引，后台界面显示为第一集、第二集。
    episode: filters.episode.trim() ? Number(filters.episode) - 1 : undefined,
  }
  page.current = 1
  void load()
}
const reset = () => { Object.assign(filters, { keyword: '', userId: '', mid: '', episode: '' }); search() }
const showReports = () => { Object.assign(filters, { keyword: '[播放报错]', userId: '', mid: '', episode: '' }); search() }
const remove = async (comment: ManagedComment) => {
  if (busy.value !== null) return
  if (!(await confirm({ title: 'Xoá bình luận', message: `Xác nhận xoá vĩnh viễn bình luận #${comment.id}? Thao tác này không thể hoàn tác.`, danger: true, confirmText: 'Xoá' }))) return
  if (busy.value !== null) return
  busy.value = comment.id
  try {
    const resp = await deleteManagedComment(comment.id)
    if (toast.result(resp, 'Đã xoá bình luận')) await load()
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    busy.value = null
  }
}
onMounted(load)
onBeforeUnmount(() => { sequence++ })
</script>

<style scoped>
.comment-content { white-space: pre-wrap; overflow-wrap: anywhere; max-width: 520px; max-height: 180px; overflow-y: auto; }
</style>
