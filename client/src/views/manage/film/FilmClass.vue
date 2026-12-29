<template>
  <div class="page">
    <UiPageHead eyebrow="Danh mục" title="Danh mục phim" desc="Danh mục cấp một quyết định việc hiển thị trên điều hướng trang người dùng, danh mục cấp hai có thể chặn riêng">
      <UiButton icon="layers" @click="toggleAll">{{ allOpen ? 'Thu gọn tất cả' : 'Mở rộng tất cả' }}</UiButton>
      <UiButton variant="danger" icon="refresh" @click="resetFilmClass">Đặt lại thông tin danh mục</UiButton>
    </UiPageHead>

    <UiTable :columns="columns" :data="rows" row-key="id" :loading="loading" empty-text="Chưa có danh mục, vui lòng thực thi thu thập trước">
      <template #cell-name="{ row }">
        <span class="cls-name" :class="{ 'is-child': row.pid != 0 }">
          <button v-if="row.pid == 0 && row.children?.length" type="button" class="cls-toggle"
                  :class="{ 'is-open': expanded.has(row.id) }" :aria-label="expanded.has(row.id) ? 'Thu gọn' : 'Mở rộng'"
                  @click="toggle(row.id)">
            <UiIcon name="chevron-right" :size="14"/>
          </button>
          <span v-else-if="row.pid == 0" class="cls-toggle"/>
          <UiTag :type="row.pid == 0 ? 'accent' : 'default'">{{ row.name }}</UiTag>
          <span v-if="row.pid == 0 && row.children?.length" class="subtle cls-count">{{ row.children.length }} danh mục con</span>
        </span>
      </template>
      <template #cell-level="{ row }">
        {{ row.pid == 0 ? 'Danh mục cấp một' : 'Danh mục cấp hai' }}
      </template>
      <template #cell-show="{ row }">
        <UiSwitch v-if="row.pid == 0" v-model="row.show" active-text="Hiển thị" inactive-text="Ẩn"
                  @change="changeClassState(row)"/>
        <UiSwitch v-else v-model="row.show" active-text="Bình thường" inactive-text="Chặn" @change="changeClassState(row)"/>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="edit" title="Chỉnh sửa" @click="openEdit(row.id)"/>
          <UiButton circle size="sm" variant="danger" icon="delete" title="Xoá" @click="delClass(row)"/>
        </span>
      </template>
    </UiTable>

    <UiDialog v-model="editOpen" title="Cập nhật thông tin danh mục" width="480px">
      <UiField label="Tên danh mục">
        <UiInput v-model="editForm.name" placeholder="Tên danh mục, dùng để hiển thị trên điều hướng trang chủ"/>
      </UiField>
      <UiField label="Cấp danh mục">
        <UiTag :type="editForm.pid == 0 ? 'accent' : 'default'">{{ editForm.pid == 0 ? 'Danh mục cấp một' : 'Danh mục cấp hai' }}</UiTag>
      </UiField>
      <UiField label="Có hiển thị hay không">
        <UiSwitch v-model="editForm.show" active-text="Hiển thị" inactive-text="Ẩn"/>
      </UiField>
      <UiField v-if="editForm.children?.length" label="Danh mục mở rộng">
        <div class="cls-subs">
          <UiTag v-for="c in editForm.children" :key="c.id">{{ c.name }}</UiTag>
        </div>
      </UiField>
      <template #footer>
        <UiButton @click="editOpen = false">Huỷ</UiButton>
        <UiButton variant="primary" @click="updateClass">Lưu</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiDialog, UiField, UiIcon, UiInput, UiPageHead, UiSwitch, UiTable, UiTag } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'name', label: 'Tên danh mục', minWidth: '220px' },
  { key: 'level', label: 'Cấp', align: 'center' },
  { key: 'show', label: 'Có hiển thị hay không', align: 'center' },
  { key: 'actions', label: 'Thao tác', align: 'center' },
]

const loading = ref(false)
const classTree = ref<any[]>([])
const expanded = reactive(new Set<number>())

// 树形数据摊平成行: 一级分类后紧跟已展开的二级分类
const rows = computed(() => {
  const out: any[] = []
  classTree.value.forEach((p) => {
    out.push(p)
    if (expanded.has(p.id)) out.push(...(p.children || []))
  })
  return out
})
const allOpen = computed(() => classTree.value.length > 0 && classTree.value.every((p) => !p.children?.length || expanded.has(p.id)))

const toggle = (id: number) => (expanded.has(id) ? expanded.delete(id) : expanded.add(id))
const toggleAll = () => {
  if (allOpen.value) expanded.clear()
  else classTree.value.forEach((p) => expanded.add(p.id))
}

const getFilmClassTree = () => {
  loading.value = true
  ApiGet('/manage/film/class/tree').then((resp: any) => {
    if (resp.code === 0) classTree.value = resp.data?.children || []
    else toast.error(resp.msg)
  }).finally(() => (loading.value = false))
}

const blankEdit = () => ({ id: -99, pid: -99, name: '', show: true, children: [] as any[] })
const editOpen = ref(false)
const editForm = ref<any>(blankEdit())

const openEdit = (id: number) => {
  ApiGet('/manage/film/class/find', { id }).then((resp: any) => {
    if (resp.code === 0) {
      editForm.value = { ...blankEdit(), ...resp.data }
      editOpen.value = true
    } else {
      toast.error(resp.msg)
    }
  })
}

const updateClass = () => {
  const { id, name, show } = editForm.value
  if (!String(name).trim()) return toast.error('Tên danh mục không được để trống')
  ApiPost('/manage/film/class/update', { id, name, show }).then((resp: any) => {
    if (toast.result(resp)) {
      editOpen.value = false
      getFilmClassTree()
    }
  })
}

const changeClassState = (row: any) => {
  ApiPost('/manage/film/class/update', { id: row.id, show: row.show }).then((resp: any) => {
    toast.result(resp)
    getFilmClassTree()
  })
}

const delClass = async (row: any) => {
  const extra = row.children?.length ? `(bên dưới còn ${row.children.length} danh mục con)` : ''
  if (!(await confirm({ title: 'Xoá danh mục', message: `Xác nhận xoá danh mục “${row.name}”${extra}?`, danger: true, confirmText: 'Xoá' }))) return
  ApiGet('/manage/film/class/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp)) getFilmClassTree()
  })
}

const resetFilmClass = async () => {
  if (!(await confirm({ title: 'Đặt lại thông tin danh mục', message: 'Sẽ lấy lại danh mục từ trang thu thập chính đã bật, ghi đè danh mục hiện tại (bao gồm tên và cài đặt hiển thị), có tiếp tục không?', danger: true, confirmText: 'Đặt lại' }))) return
  // 后端异步采集分类, 稍后再刷新列表
  ApiGet('/manage/spider/class/cover').then((resp: any) => {
    if (toast.result(resp)) setTimeout(getFilmClassTree, 3000)
  })
}

onMounted(getFilmClassTree)
</script>

<style scoped>
.cls-name {
  display: inline-flex;
  align-items: center;
  gap: .4rem;
}

.cls-name.is-child {
  padding-left: 2.1rem;
}

.cls-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  color: var(--fg-subtle);
  transition: transform .2s var(--ease), background-color .18s var(--ease);
}

button.cls-toggle:hover {
  background: var(--surface-2);
  color: var(--accent);
}

.cls-toggle.is-open {
  transform: rotate(90deg);
}

.cls-count {
  font-size: 12px;
}

.cls-subs {
  display: flex;
  flex-wrap: wrap;
  gap: .35rem;
  padding-top: .35rem;
}
</style>
