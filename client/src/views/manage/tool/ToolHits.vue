<template>
  <div class="page">
    <UiPageHead eyebrow="Công cụ" title="Điều chỉnh độ phổ biến hàng loạt"
                desc="Điều chỉnh độ phổ biến hàng loạt theo tên phim, để mục “Đang thịnh hành” ở trang chủ và bảng xếp hạng độ phổ biến hiển thị phim mong muốn"/>

    <form class="panel hits" @submit.prevent="run">
      <UiField label="Tên phim" hint="Mỗi dòng một tên, tối đa 200, tên trùng sẽ tự động bị loại bỏ" stack>
        <textarea v-model="form.names" class="hits__names" rows="10" aria-label="Danh sách tên phim"
                  placeholder="Mỗi dòng điền một tên phim, ví dụ:&#10;Tên phim thứ nhất&#10;Tên phim thứ hai&#10;Tên phim thứ ba"/>
      </UiField>
      <div class="hits__row">
        <UiField label="Giá trị độ phổ biến">
          <UiNumber v-model="form.value" :min="0" :max="1000000000" :step="1"/>
        </UiField>
        <UiField label="Cách thao tác">
          <UiRadioGroup v-model="form.mode" :options="modeOptions"/>
        </UiField>
      </div>
      <UiField label="Thời gian cập nhật" hint="Bảng thịnh hành tuần này chỉ gồm phim được cập nhật trong 7 ngày, khi chọn các phim này sẽ đồng thời vào bảng xếp hạng">
        <UiSwitch v-model="form.refresh" active-text="Đồng thời làm mới" inactive-text="Giữ nguyên"/>
      </UiField>
      <div class="hits__foot">
        <span class="subtle">Đã điền {{ nameCount }} tên phim</span>
        <span class="grow"/>
        <UiButton variant="primary" native-type="submit" :loading="loading">Thực thi</UiButton>
      </div>
    </form>

    <section v-if="result" class="panel hits__result">
      <header class="hits__result-head">
        <strong>Kết quả xử lý</strong>
        <span class="subtle">Đã cập nhật {{ result.updated }} · Không khớp {{ result.missing }} · Xung đột ứng viên {{ result.ambiguous }}</span>
      </header>
      <ul class="hits__list">
        <li v-for="item in result.list" :key="item.name" class="hits__item">
          <span class="hits__name line-1" :title="item.name">{{ item.name }}</span>
          <span class="hits__meta subtle">{{ describe(item) }}</span>
          <UiTag :type="statusType(item.status)">{{ statusLabel(item.status) }}</UiTag>
        </li>
      </ul>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiField, UiNumber, UiPageHead, UiRadioGroup, UiSwitch, UiTag } from '@/components/ui'
import type { UiOption } from '@/components/ui'

/*
  工具: 批量热度
  名称按行拆分并去重, 后端先精确匹配影片名, 没有精确命中时退回模糊匹配,
  模糊命中多个候选时不修改, 由管理员改用全名重新提交
*/
interface HitsResultItem {
  name: string
  status: 'updated' | 'similar' | 'ambiguous' | 'missing'
  count?: number
  hits?: number
  matches?: string[]
}

interface HitsResult {
  list: HitsResultItem[]
  updated: number
  missing: number
  ambiguous: number
}

const MAX_NAMES = 200
const modeOptions: UiOption[] = [
  { label: 'Đặt thành giá trị chỉ định', value: 'set' },
  { label: 'Tăng trên độ phổ biến gốc', value: 'add' },
]
const form = reactive({ names: '', value: 1000, mode: 'add', refresh: true })
const loading = ref(false)
const result = ref<HitsResult | null>(null)

const nameList = computed(() => {
  const seen = new Set<string>()
  const list: string[] = []
  form.names.split('\n').forEach((raw) => {
    const name = raw.trim()
    if (!name || seen.has(name)) return
    seen.add(name)
    list.push(name)
  })
  return list
})
const nameCount = computed(() => nameList.value.length)

const statusLabel = (status: string) => ({
  updated: 'Đã cập nhật', similar: 'Khớp gần đúng', ambiguous: 'Nhiều ứng viên', missing: 'Không khớp',
} as Record<string, string>)[status] || status
const statusType = (status: string) => (
  status === 'updated' ? 'success' : status === 'missing' ? 'danger' : 'warning'
) as 'success' | 'warning' | 'danger'

const describe = (item: HitsResultItem) => {
  if (item.status === 'updated') return `Độ phổ biến đã cập nhật thành ${item.hits}${item.count && item.count > 1 ? ` · Tổng ${item.count} phim` : ''}`
  if (item.status === 'similar') return `Khớp theo “${(item.matches || []).join(', ')}” · Độ phổ biến ${item.hits}`
  if (item.status === 'ambiguous') return `Ứng viên: ${(item.matches || []).join(', ')}`
  return 'Không tìm thấy phim cùng tên trong thư viện'
}

const run = async () => {
  if (loading.value) return
  if (!nameList.value.length) return toast.error('Vui lòng điền ít nhất một tên phim')
  if (nameList.value.length > MAX_NAMES) return toast.error(`Mỗi lần xử lý tối đa ${MAX_NAMES} tên phim`)
  const action = form.mode === 'add' ? `tăng thêm ${form.value}` : `đặt thành ${form.value}`
  const message = `Sẽ ${action} độ phổ biến của ${nameList.value.length} tên phim${form.refresh ? ', đồng thời làm mới thời gian cập nhật' : ''}, có tiếp tục không?`
  if (!(await confirm({ title: 'Điều chỉnh độ phổ biến hàng loạt', message, confirmText: 'Thực thi' }))) return
  loading.value = true
  try {
    const resp: any = await ApiPost('/manage/tool/hits', {
      names: nameList.value, value: form.value, mode: form.mode, refresh: form.refresh,
    })
    if (toast.result(resp, 'Hoàn tất xử lý độ phổ biến')) result.value = resp.data
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.hits {
  max-width: 860px;
  padding: 1.5rem;
  --field-label-w: 96px;
}

.hits__names {
  width: 100%;
  min-height: 180px;
  padding: .6rem .75rem;
  font: inherit;
  font-size: 13.5px;
  line-height: 1.7;
  color: var(--fg);
  border-radius: var(--r-sm);
  border: 1px solid var(--line-strong);
  background: var(--bg);
  resize: vertical;
}

.hits__names::placeholder {
  color: var(--fg-faint);
}

.hits__row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1.5rem;
  margin-top: .95rem;
}

.hits__row .ui-field + .ui-field {
  margin-top: 0;
}

.hits__foot {
  display: flex;
  align-items: center;
  gap: .5rem;
  margin-top: 1.5rem;
  padding-top: 1.25rem;
  border-top: 1px solid var(--line);
}

.grow {
  flex: 1 1 auto;
}

.hits__result {
  max-width: 860px;
  margin-top: 1rem;
  padding: 1.2rem 1.5rem;
}

.hits__result-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: .5rem;
  padding-bottom: .6rem;
  font-size: 13.5px;
  border-bottom: 1px solid var(--line);
}

.hits__list {
  display: flex;
  flex-direction: column;
}

.hits__item {
  display: flex;
  align-items: center;
  gap: .75rem;
  padding: .55rem 0;
  font-size: 13px;
  border-bottom: 1px solid var(--line);
}

.hits__item:last-child {
  border-bottom: 0;
}

.hits__name {
  flex: 0 1 200px;
  min-width: 0;
  font-weight: 500;
  color: var(--fg);
}

.hits__meta {
  flex: 1 1 auto;
  min-width: 0;
  overflow-wrap: anywhere;
}

@media (max-width: 720px) {
  .hits__row {
    grid-template-columns: minmax(0, 1fr);
    gap: .95rem;
  }
}
</style>
