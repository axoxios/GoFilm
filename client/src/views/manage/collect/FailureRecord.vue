<template>
  <div class="page">
    <UiPageHead eyebrow="Bản ghi thất bại" title="Bản ghi thất bại" desc="Các yêu cầu phân trang thất bại trong quá trình thu thập, có thể thử lại từng mục hoặc hàng loạt">
      <UiButton variant="primary" icon="refresh" @click="collectRecoverAll">Thử lại tất cả</UiButton>
      <UiButton icon="broom" @click="cleanDoneRecord">Xoá các mục đã xử lý</UiButton>
      <UiButton variant="danger" icon="delete" @click="cleanAllRecord">Xoá tất cả</UiButton>
    </UiPageHead>

    <form class="panel admin-filters" @submit.prevent="filterRecord">
      <UiSelect v-model="params.originId" :options="options.origin" label-key="name" value-key="value"
                placeholder="Nguồn thu thập"/>
      <UiSelect v-model="params.status" :options="options.status" label-key="name" value-key="value"
                placeholder="Trạng thái bản ghi" :empty-value="-1"/>
      <UiDateRange v-model="dateGroup" class="is-wide"/>
      <div class="admin-filters__actions">
        <UiButton variant="primary" icon="search" native-type="submit">Truy vấn</UiButton>
        <UiButton @click="resetFilter">Đặt lại</UiButton>
      </div>
    </form>

    <UiTable :columns="columns" :data="records" row-key="ID" :loading="loading" max-height="calc(100vh - 360px)"
             empty-text="Chưa có bản ghi thất bại">
      <template #cell-ID="{ row }">
        <span class="admin-mono subtle">{{ row.ID }}</span>
      </template>
      <template #cell-originName="{ row }">
        <UiTag type="accent">{{ row.originName }}</UiTag>
      </template>
      <template #cell-originId="{ row }">
        <span class="admin-mono">{{ row.originId }}</span>
      </template>
      <template #cell-collectType="{ row }">
        {{ row.collectType == 0 ? 'Chi tiết phim' : 'Không rõ' }}
      </template>
      <template #cell-cause="{ row }">
        <span class="cause line-2" :title="row.cause">{{ row.cause }}</span>
      </template>
      <template #cell-status="{ row }">
        <UiTag :type="row.status == 1 ? 'warning' : 'success'">{{ row.status == 1 ? 'Chờ thử lại' : 'Đã xử lý' }}</UiTag>
      </template>
      <template #cell-UpdatedAt="{ row }">
        <span class="admin-mono">{{ row.timeFormat }}</span>
      </template>
      <template #cell-actions="{ row }">
        <UiButton circle size="sm" variant="success" icon="refresh" title="Thử thu thập lại" @click="collectRecover(row.ID)"/>
      </template>
    </UiTable>

    <div class="admin-toolbar">
      <span/>
      <UiPagination v-model:current="page.current" v-model:page-size="page.pageSize" :total="page.total"
                    :page-sizes="[10, 20, 50, 100, 500]" jumper @change="getRecords"/>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ApiGet } from '@/utils/request'
import { fmt } from '@/utils/format'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiDateRange, UiPageHead, UiPagination, UiSelect, UiTable, UiTag } from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'ID', label: 'Số thứ tự' },
  { key: 'originName', label: 'Trang thu thập', align: 'center' },
  { key: 'originId', label: 'ID nguồn thu thập', align: 'center' },
  { key: 'collectType', label: 'Loại thu thập', align: 'center' },
  { key: 'pageNumber', label: 'Số trang phân trang', align: 'center' },
  { key: 'hour', label: 'Thời lượng thu thập', align: 'center' },
  { key: 'cause', label: 'Nguyên nhân thất bại', minWidth: '200px' },
  { key: 'status', label: 'Trạng thái', align: 'center' },
  { key: 'UpdatedAt', label: 'Thời gian thực thi', align: 'center' },
  { key: 'actions', label: 'Thao tác', align: 'center' },
]

const loading = ref(false)
const records = ref<any[]>([])
const page = reactive({ current: 1, pageCount: 0, pageSize: 10, total: 0 })
const params = reactive({ originId: '', status: -1, beginTime: '', endTime: '' })
const dateGroup = ref<string[]>([])
const options = reactive<{ origin: any[], status: any[] }>({ origin: [], status: [] })

const getRecords = () => {
  loading.value = true
  ApiGet('/manage/collect/record/list', { ...params, current: page.current, pageSize: page.pageSize }).then((resp: any) => {
    if (resp.code === 0) {
      records.value = (resp.data.list || []).map((item: any) => ({
        ...item,
        timeFormat: fmt.dateFormat(new Date(item.UpdatedAt).getTime()),
      }))
      Object.assign(page, resp.data.params.paging)
      options.origin = resp.data.options?.origin || []
      options.status = resp.data.options?.status || []
    } else {
      toast.error(resp.msg)
    }
  }).finally(() => (loading.value = false))
}

const filterRecord = () => {
  const [begin = '', end = ''] = dateGroup.value
  params.beginTime = begin
  params.endTime = end
  page.current = 1
  getRecords()
}

const resetFilter = () => {
  Object.assign(params, { originId: '', status: -1, beginTime: '', endTime: '' })
  dateGroup.value = []
  page.current = 1
  getRecords()
}

const collectRecover = (id: number) => {
  ApiGet('/manage/collect/record/retry', { id }).then((resp: any) => {
    if (toast.result(resp)) getRecords()
  })
}

// 批量操作统一走确认弹窗
const runConfirmed = async (title: string, message: string, url: string, danger = false) => {
  if (!(await confirm({ title, message, confirmText: 'Thực thi', danger }))) return
  ApiGet(url).then((resp: any) => {
    if (toast.result(resp)) getRecords()
  })
}

const collectRecoverAll = () =>
    runConfirmed('Xử lý bản ghi thu thập thất bại', 'Có thu thập lại toàn bộ bản ghi thất bại không?', '/manage/collect/record/retry/all')
const cleanDoneRecord = () =>
    runConfirmed('Xoá bản ghi', 'Có xoá toàn bộ bản ghi đã xử lý không? Bản ghi chưa xử lý sẽ được giữ lại.', '/manage/collect/record/clear/done')
const cleanAllRecord = () =>
    runConfirmed('Xoá bản ghi', 'Có xoá toàn bộ bản ghi thất bại không? Thao tác này không thể hoàn tác.', '/manage/collect/record/clear/all', true)

onMounted(getRecords)
</script>

<style scoped>
.cause {
  color: var(--danger);
  font-size: 12.5px;
}
</style>
