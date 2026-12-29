<template>
  <div class="page">
    <UiPageHead eyebrow="Lịch trình" title="Tác vụ định kỳ" desc="Thực thi thu thập hoặc thử lại các mục thất bại theo chu kỳ bằng biểu thức Cron">
      <UiButton variant="primary" icon="clock" @click="openAdd">Tạo tác vụ định kỳ</UiButton>
    </UiPageHead>

    <UiTable :columns="columns" :data="taskList" row-key="id" :loading="loading" empty-text="Chưa có tác vụ định kỳ">
      <template #cell-id="{ row }">
        <span class="admin-mono subtle">{{ row.id }}</span>
      </template>
      <template #cell-spec="{ row }">
        <code class="admin-mono nowrap">{{ row.spec }}</code>
      </template>
      <template #cell-model="{ row }">
        <UiTag type="accent">{{ modelText(row.model) }}</UiTag>
      </template>
      <template #cell-state="{ row }">
        <UiSwitch v-model="row.state" @change="changeTaskState(row)"/>
      </template>
      <template #cell-preV="{ row }">
        <span class="admin-mono">{{ timeText(row.preV) }}</span>
      </template>
      <template #cell-next="{ row }">
        <span class="admin-mono">{{ timeText(row.next) }}</span>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" icon="edit" title="Chỉnh sửa" @click="openEdit(row.id)"/>
          <UiButton circle size="sm" variant="danger" icon="delete" title="Xoá" @click="delTask(row)"/>
        </span>
      </template>
    </UiTable>

    <!-- 创建任务 -->
    <UiDialog v-model="addOpen" title="Tạo tác vụ định kỳ" width="600px">
      <UiField label="Chu kỳ tác vụ" hint="Biểu thức Cron (gồm giây), ví dụ: 0 */20 * * * ? nghĩa là thực thi mỗi 20 phút">
        <UiInput v-model="addForm.spec" placeholder="0 */20 * * * ?"/>
      </UiField>
      <UiField label="Mô tả tác vụ">
        <UiInput v-model="addForm.remark" placeholder="Thông tin mô tả tác vụ định kỳ"/>
      </UiField>
      <UiField label="Loại tác vụ" :hint="modelOptions.find((m) => m.value === addForm.model)?.hint">
        <UiRadioGroup v-model="addForm.model" :options="modelOptions"/>
      </UiField>
      <UiField v-if="addForm.model == 1" label="Liên kết nguồn">
        <UiSelect v-model="addForm.ids" :options="options" label-key="name" value-key="id" multiple :max-tags="3"
                  placeholder="Chọn trang cần thu thập"/>
      </UiField>
      <UiField v-if="addForm.model != 2" label="Thời lượng thu thập" hint="Thu thập phim được cập nhật trong x giờ gần nhất, số âm nghĩa là thu thập tất cả">
        <UiNumber v-model="addForm.time" :step="1" unit="giờ"/>
      </UiField>
      <UiField label="Trạng thái tác vụ">
        <UiSwitch v-model="addForm.state" active-text="Bật" inactive-text="Tắt"/>
      </UiField>
      <template #footer>
        <UiButton @click="addOpen = false">Huỷ</UiButton>
        <UiButton variant="primary" @click="addTask">Thêm</UiButton>
      </template>
    </UiDialog>

    <!-- 修改任务: 周期和类型创建后不可修改 -->
    <UiDialog v-model="editOpen" title="Sửa tác vụ định kỳ" width="600px">
      <UiField label="Mã định danh tác vụ">
        <span class="admin-mono field-text">{{ editForm.id }}</span>
      </UiField>
      <UiField label="Chu kỳ tác vụ">
        <code class="admin-mono field-text">{{ editForm.spec }}</code>
      </UiField>
      <UiField label="Loại tác vụ">
        <UiTag type="accent">{{ modelText(editForm.model) }}</UiTag>
      </UiField>
      <UiField label="Mô tả tác vụ">
        <UiInput v-model="editForm.remark" placeholder="Thông tin mô tả tác vụ định kỳ"/>
      </UiField>
      <UiField v-if="editForm.model == 1" label="Liên kết nguồn">
        <UiSelect v-model="editForm.ids" :options="options" label-key="name" value-key="id" multiple :max-tags="3"
                  placeholder="Chọn trang cần thu thập"/>
      </UiField>
      <UiField v-if="editForm.model != 2" label="Thời lượng thu thập" hint="Thu thập phim được cập nhật trong x giờ gần nhất, số âm nghĩa là thu thập tất cả">
        <UiNumber v-model="editForm.time" :step="1" unit="giờ"/>
      </UiField>
      <UiField label="Trạng thái tác vụ">
        <UiSwitch v-model="editForm.state" active-text="Bật" inactive-text="Tắt"/>
      </UiField>
      <template #footer>
        <UiButton @click="editOpen = false">Huỷ</UiButton>
        <UiButton variant="primary" @click="updateTask">Lưu</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import {
  UiButton, UiDialog, UiField, UiInput, UiNumber, UiPageHead, UiRadioGroup, UiSelect, UiSwitch, UiTable, UiTag,
} from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'id', label: 'ID tác vụ' },
  { key: 'remark', label: 'Mô tả tác vụ', minWidth: '160px' },
  { key: 'spec', label: 'Chu kỳ' },
  { key: 'model', label: 'Loại tác vụ', align: 'center' },
  { key: 'state', label: 'Bật', align: 'center' },
  { key: 'preV', label: 'Lần thực thi trước', align: 'center' },
  { key: 'next', label: 'Lần thực thi tiếp theo', align: 'center' },
  { key: 'actions', label: 'Thao tác', align: 'center' },
]

const modelOptions = [
  { label: 'Cập nhật tự động', value: 0, hint: 'Thực thi tác vụ thu thập của toàn bộ trang đã bật' },
  { label: 'Cập nhật tuỳ chỉnh', value: 1, hint: 'Chỉ thực thi tác vụ thu thập của trang được chỉ định' },
  { label: 'Thử thu thập lại', value: 2, hint: 'Thử lại các bản ghi thu thập thất bại' },
]
// 后端对未执行过的任务返回 Go 的零值时间 0001-01-01, 显示为「尚未执行」
const timeText = (t?: string) => (!t || t.startsWith('0001-') ? 'Chưa thực thi' : t)
const modelText = (m: number) => modelOptions.find((o) => o.value === m)?.label ?? 'Không rõ'

const loading = ref(false)
const taskList = ref<any[]>([])
const options = ref<any[]>([])

const blankAdd = () => ({ spec: '', remark: '', model: 1, ids: [] as string[], time: 0, state: false })
const blankEdit = () => ({ id: '', cid: '', spec: '', remark: '', model: 1, ids: [] as string[], time: 0, state: false })
const addOpen = ref(false)
const editOpen = ref(false)
const addForm = ref(blankAdd())
const editForm = ref<any>(blankEdit())

const getTaskList = () => {
  loading.value = true
  ApiGet('/manage/cron/list').then((resp: any) => {
    if (resp.code === 0) {
      taskList.value = resp.data || []
    } else {
      taskList.value = []
      toast.warning(resp.msg)
    }
  }).finally(() => (loading.value = false))
}

const getOptions = () => {
  ApiGet('/manage/collect/options').then((resp: any) => {
    if (resp.code === 0) options.value = resp.data || []
    else toast.error(resp.msg)
  })
}

const openAdd = () => {
  addForm.value = blankAdd()
  addOpen.value = true
  getOptions()
}

const addTask = () => {
  if (!addForm.value.spec.trim()) return toast.error('Chu kỳ tác vụ không được để trống')
  ApiPost('/manage/cron/add', addForm.value).then((resp: any) => {
    if (toast.result(resp)) {
      addOpen.value = false
      getTaskList()
    }
  })
}

const openEdit = (id: string) => {
  getOptions()
  ApiGet('/manage/cron/find', { id }).then((resp: any) => {
    if (resp.code === 0) {
      editForm.value = { ...blankEdit(), ...resp.data, ids: resp.data?.ids || [] }
      editOpen.value = true
    } else {
      toast.error(resp.msg)
    }
  })
}

const updateTask = () => {
  const { id, ids, time, state, remark } = editForm.value
  ApiPost('/manage/cron/update', { id, ids, time, state, remark }).then((resp: any) => {
    if (toast.result(resp)) {
      editOpen.value = false
      getTaskList()
    }
  })
}

const delTask = async (row: any) => {
  if (!(await confirm({ title: 'Xoá tác vụ định kỳ', message: `Xác nhận xoá tác vụ “${row.remark || row.id}”?`, danger: true, confirmText: 'Xoá' }))) return
  ApiGet('/manage/cron/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp)) getTaskList()
  })
}

const changeTaskState = (row: any) => {
  ApiPost('/manage/cron/change', { id: row.id, state: row.state }).then((resp: any) => {
    toast.result(resp)
    getTaskList()
  })
}

onMounted(getTaskList)
</script>

<style scoped>
.nowrap {
  white-space: nowrap;
}

.field-text {
  display: inline-block;
  padding-top: .5rem;
  color: var(--fg);
}
</style>
