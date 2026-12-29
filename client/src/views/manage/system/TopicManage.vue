<template>
  <div class="page">
    <UiPageHead eyebrow="Chuyên đề" title="Bộ sưu tập chuyên đề" desc="Gom phim theo loạt, giá trị sắp xếp càng nhỏ càng ở phía trước">
      <UiButton variant="primary" icon="plus" @click="openEdit()">Thêm chuyên đề mới</UiButton>
    </UiPageHead>

    <UiTable :columns="columns" :data="list" row-key="id" :loading="loading" empty-text="Chưa có dữ liệu chuyên đề">
      <template #cell-cover="{ row }">
        <img v-if="row.cover" class="admin-thumb tp-cover" :src="row.cover" alt="" loading="lazy"
             @click="Preview([row.cover])"/>
        <span v-else class="subtle">—</span>
      </template>
      <template #cell-name="{ row }">
        <strong class="tp-name">{{ row.name }}</strong>
      </template>
      <template #cell-remark="{ row }">
        <span class="line-2 tp-remark" :title="row.remark">{{ row.remark || '—' }}</span>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="external" title="Xem ở trang người dùng" @click="viewTopic(row.id)"/>
          <UiButton circle size="sm" icon="edit" title="Chỉnh sửa" @click="openEdit(row)"/>
          <UiButton circle size="sm" variant="danger" icon="delete" title="Xoá" @click="remove(row)"/>
        </span>
      </template>
    </UiTable>

    <UiDialog v-model="dialog" :title="form.id ? 'Chỉnh sửa chuyên đề' : 'Thêm chuyên đề mới'" width="600px">
      <UiField label="Tên chuyên đề">
        <UiInput v-model="form.name" placeholder="Ví dụ: Loạt phim hành động"/>
      </UiField>
      <UiField label="Ảnh bìa">
        <div class="admin-inline">
          <UiInput v-model="form.cover" placeholder="Liên kết hình ảnh bìa" clearable/>
          <UiUpload :loading="uploading" @file="onUpload"/>
        </div>
      </UiField>
      <UiField label="Giá trị sắp xếp">
        <UiNumber v-model="form.sort" :min="0" :max="9999"/>
      </UiField>
      <UiField label="Thêm phim" hint="Tìm tên phim, có thể chọn nhiều; sau khi nhấn thêm sẽ nối theo thứ tự đã chọn và tự động loại bỏ trùng lặp">
        <div class="tp-picker">
          <UiSelect :key="pickerKey" v-model="pickIds" :options="filmOptions" label-key="name" value-key="id" remote multiple clearable :loading="searching"
                    placeholder="Nhập tên phim để tìm" @search="searchFilm"/>
          <UiButton :disabled="!pickIds.length" @click="appendFilms">Thêm mục đã chọn ({{ pickIds.length }})</UiButton>
        </div>
      </UiField>
      <UiField label="ID phim" :hint="`Tổng ${midCount} phim, nhiều ID cách nhau bằng dấu phẩy, thứ tự chính là thứ tự hiển thị ở trang người dùng`">
        <UiInput v-model="form.mids" type="textarea" :rows="3" placeholder="Ví dụ: 12345,23456"/>
      </UiField>
      <UiField label="Mô tả">
        <UiInput v-model="form.remark" type="textarea" :rows="2" placeholder="Mô tả chuyên đề"/>
      </UiField>
      <template #footer>
        <UiButton @click="dialog = false">Huỷ</UiButton>
        <UiButton variant="primary" :loading="saving" @click="save">Lưu</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { uploadImage } from '@/utils/upload'
import { Preview } from '@/utils/preview'
import { UiButton, UiDialog, UiField, UiInput, UiNumber, UiPageHead, UiSelect, UiTable, UiUpload } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'id', label: 'ID', width: '64px' },
  { key: 'cover', label: 'Ảnh bìa', align: 'center' },
  { key: 'name', label: 'Tên chuyên đề', minWidth: '140px' },
  { key: 'sort', label: 'Sắp xếp', align: 'center', sortable: true },
  { key: 'total', label: 'Số phim', align: 'center', sortable: true },
  { key: 'remark', label: 'Mô tả', minWidth: '200px' },
  { key: 'actions', label: 'Thao tác', align: 'center' },
]

const list = ref<any[]>([])
const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const dialog = ref(false)
const form = reactive({ id: 0, name: '', cover: '', sort: 0, mids: '', remark: '' })

const parseMids = (s: string) => s.split(/[,，\s]+/).map((x) => x.trim()).filter(Boolean)
const midCount = computed(() => parseMids(form.mids).length)

const load = () => {
  loading.value = true
  ApiGet('/manage/topic/list').then((resp: any) => {
    list.value = resp?.code === 0 && Array.isArray(resp.data) ? resp.data : []
  }).finally(() => (loading.value = false))
}

const openEdit = (row?: any) => {
  Object.assign(form, {
    id: row?.id ?? 0,
    name: row?.name ?? '',
    cover: row?.cover ?? '',
    sort: row?.sort ?? 0,
    mids: Array.isArray(row?.mids) ? row.mids.join(',') : '',
    remark: row?.remark ?? '',
  })
  searchSeq++
  searching.value = false
  pickIds.value = []
  pickerKey.value++
  filmOptions.value = []
  dialog.value = true
}

const save = () => {
  if (!form.name.trim()) return toast.error('Tên chuyên đề không được để trống')
  const url = form.id ? '/manage/topic/update' : '/manage/topic/add'
  saving.value = true
  // 统一成英文逗号分隔并去重
  const mids = [...new Set(parseMids(form.mids))].join(',')
  ApiPost(url, { ...form, mids }).then((resp: any) => {
    if (toast.result(resp, 'Lưu thành công')) {
      dialog.value = false
      load()
    }
  }).finally(() => (saving.value = false))
}

const remove = async (row: any) => {
  if (!(await confirm({ title: 'Xoá chuyên đề', message: `Xác nhận xoá chuyên đề “${row.name}”?`, danger: true, confirmText: 'Xoá' }))) return
  ApiGet('/manage/topic/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp, 'Xoá thành công')) load()
  })
}

const viewTopic = (id: number) => window.open(`/topic/${id}`, '_blank', 'noopener')

const onUpload = async (file: File) => {
  uploading.value = true
  const url = await uploadImage(file)
  uploading.value = false
  if (url) form.cover = url
}

// ---------------------------- 搜索添加影片 ----------------------------
const pickIds = ref<string[]>([])
const pickerKey = ref(0)
const filmOptions = ref<any[]>([])
const searching = ref(false)
let searchSeq = 0

const searchFilm = (keyword: string) => {
  const seq = ++searchSeq
  if (!keyword) {
    searching.value = false
    return
  }
  searching.value = true
  ApiGet('/searchFilm', { keyword, current: 1 }).then((resp: any) => {
    if (seq !== searchSeq) return
    filmOptions.value = resp.code === 0 ? resp.data?.list || [] : []
  }).finally(() => {
    if (seq === searchSeq) searching.value = false
  })
}

const appendFilms = () => {
  const mids = [...new Set(parseMids(form.mids))]
  const added = pickIds.value.filter((id) => !mids.includes(id))
  form.mids = [...mids, ...added].join(',')
  if (added.length) toast.success(`Đã thêm ${added.length} phim`)
  else toast.warning('Phim đã chọn đã có trong chuyên đề')
  pickIds.value = []
}

onMounted(load)
</script>

<style scoped>
.tp-picker {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: .5rem;
}

.tp-cover {
  width: 72px;
  height: 44px;
  margin: 0 auto;
}

.tp-name {
  font-weight: 600;
  color: var(--fg);
}

.tp-remark {
  max-width: 320px;
  font-size: 13px;
}
</style>
