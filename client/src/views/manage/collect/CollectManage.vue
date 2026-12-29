<template>
  <div class="page">
    <UiPageHead title="Thu thập phim">
      <UiButton variant="primary" icon="plus" @click="openAdd">Thêm trang thu thập</UiButton>
      <UiButton icon="send" @click="openBatch">Thu thập một chạm</UiButton>
    </UiPageHead>

    <p v-if="!loading && siteList.length && !hasMaster" class="master-tip" role="alert">
      <UiIcon name="warning" :size="16"/>
      <span>Hiện chưa có <b>trang thu thập chính</b> nào đang bật. Trang phụ chỉ thu thập địa chỉ phát, thông tin phim do trang chính lưu vào kho, vì vậy nếu chỉ thu thập trang phụ thì trang người dùng sẽ không có phim.
        Vui lòng nhấn “Chỉnh sửa” ở một trang nào đó, đặt trọng số trang thành “Trang chính” và bật lên rồi mới thu thập.</span>
    </p>

    <details class="collect-guide">
      <summary><UiIcon name="warning" :size="16"/>Lưu ý trước khi thu thập<span class="collect-guide__hint">Chuyển trang chính và phạm vi thu thập tăng dần</span></summary>
      <p>Juliang mặc định thu thập trang phát đầy đủ của jlplayer, hỗ trợ chuyển luồng phát thủ công. Sau khi chuyển trang chính, ID phim từ nguồn thượng nguồn sẽ khác trang cũ, vui lòng xác nhận cách xử lý thư viện phim cũ và ánh xạ danh mục trước khi bật thu thập; đừng chạy ngay “Xoá sạch và thu thập lại”. Phạm vi tăng dần từ 1–168 giờ, khuyến nghị 24 giờ.</p>
    </details>

    <!-- 采集任务进度 -->
    <section v-if="tasks.length" class="tasks" aria-label="Tiến trình tác vụ thu thập">
      <header class="tasks__head">
        <h2 class="tasks__title">Tác vụ thu thập</h2>
        <span class="subtle tasks__hint">{{ runningCount ? `${runningCount} tác vụ đang chạy, tự động làm mới` : 'Tác vụ đã kết thúc được giữ lại 30 phút' }}</span>
      </header>
      <article v-for="t in tasks" :key="taskKey(t)" class="task" :class="`task--${t.status}`">
        <div class="task__row">
          <span class="task__name">{{ t.name }}</span>
          <UiTag :type="STATUS[t.status]?.tag ?? 'default'">{{ STATUS[t.status]?.text ?? t.status }}</UiTag>
          <span class="task__stage subtle">{{ isActive(t) ? t.stage : hourText(t.hour) }}</span>
          <span class="grow"/>
          <span class="admin-mono task__count">
            {{ t.done + t.failed }} / {{ t.total || '?' }} trang<template v-if="t.failed"> · Thất bại {{ t.failed }}</template>
            <template v-if="t.skipped"> · Bỏ qua {{ t.skipped }} phim</template>
          </span>
          <span class="admin-mono subtle task__time">{{ elapsed(t) }}</span>
          <UiButton v-if="t.status === 'running'" size="sm" :loading="stopPending.has(taskKey(t))"
                    :disabled="!t.taskToken" :title="t.taskToken ? 'Dừng lần thu thập này' : 'Vui lòng làm mới tiến trình rồi mới dừng'"
                    @click="stopTask(t)">Dừng</UiButton>
          <button v-if="!isActive(t)" type="button" class="task__close" title="Đóng" aria-label="Đóng tác vụ này"
                  @click="removeTask(t)">
            <UiIcon name="close" :size="14"/>
          </button>
        </div>
        <div class="task__bar" role="progressbar" :aria-valuenow="percent(t)" aria-valuemin="0" aria-valuemax="100">
          <span class="task__bar-ok" :style="{ width: `${barPart(t, t.done)}%` }"/>
          <span class="task__bar-fail" :style="{ width: `${barPart(t, t.failed)}%` }"/>
        </div>
        <p v-if="t.status === 'stopping'" class="task__msg task__msg--ok">Đang dừng, chờ các trang đang xử lý hoàn tất; dữ liệu đã thu thập sẽ được giữ lại.</p>
        <p v-else-if="t.status === 'stopped'" class="task__msg task__msg--ok">{{ t.message || 'Lần thu thập này đã dừng, dữ liệu đã thu thập được giữ lại; không hỗ trợ khôi phục, bạn có thể bắt đầu thu thập lại.' }}</p>
        <p v-else-if="t.message && t.status !== 'success'" class="task__msg">{{ t.message }}</p>
        <p v-else-if="t.status === 'success'" class="task__msg task__msg--ok">Thu thập hoàn tất, sẽ tự động đóng sau vài giây</p>
      </article>
    </section>

    <div class="admin-list-head"><span class="admin-list-head__title">Danh sách trang thu thập<span class="admin-list-head__count">Tổng {{ siteList.length }} trang</span></span></div>
    <UiTable :columns="columns" :data="siteList" row-key="id" :loading="loading" empty-text="Chưa có trang thu thập nào, nhấn “Thêm trang thu thập” để bắt đầu cấu hình">
      <template #cell-name="{ row }">
        <span class="site-name">{{ row.name }}</span>
      </template>
      <template #cell-uri="{ row }">
        <a class="site-uri line-1" :href="row.uri" target="_blank" rel="noreferrer" :title="row.uri">{{ row.uri }}</a>
      </template>
      <template #cell-resultModel="{ row }">
        <UiTag>{{ row.resultModel == 0 ? 'JSON' : 'XML' }}</UiTag>
      </template>
      <template #cell-collectType="{ row }">
        <UiTag>{{ typeText(row.collectType) }}</UiTag>
      </template>
      <template #cell-grade="{ row }">
        <UiTag :type="row.grade == 0 ? 'accent' : 'default'">{{ row.grade == 0 ? 'Trang thu thập chính' : 'Trang phụ' }}</UiTag>
      </template>
      <template #cell-interval="{ row }">
        <span class="admin-mono">{{ row.interval > 0 ? `${row.interval} ms` : 'Không giới hạn' }}</span>
      </template>
      <template #cell-syncPictures="{ row }">
        <UiSwitch v-model="row.syncPictures" :disabled="row.grade == 1" @change="changeSourceState(row)"/>
      </template>
      <template #cell-state="{ row }">
        <UiSwitch v-model="row.state" @change="changeSourceState(row)"/>
      </template>
      <template #cell-cd="{ row }">
        <UiSelect v-model="row.cd" :options="collectDuration" size="sm"/>
      </template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton circle size="sm" variant="success" icon="play" title="Bắt đầu thu thập" :disabled="siteBusy(row.id)" @click="startTask(row)"><span class="admin-action-label">Thu thập</span></UiButton>
          <UiButton circle size="sm" icon="layers" title="Ánh xạ danh mục" @click="openMapping(row)"><span class="admin-action-label">Ánh xạ</span></UiButton>
          <UiButton circle size="sm" icon="edit" title="Chỉnh sửa" @click="openEdit(row.id)"><span class="admin-action-label">Chỉnh sửa</span></UiButton>
          <UiButton circle size="sm" variant="danger" icon="delete" title="Xoá" @click="delSourceSite(row)"><span class="admin-action-label">Xoá</span></UiButton>
        </span>
      </template>
    </UiTable>

    <div class="admin-toolbar">
      <p class="subtle tip">Chỉ trang thu thập chính mới có thể bật đồng bộ hình ảnh; “Phương thức thu thập” quyết định khoảng thời gian thu thập của từng trang.</p>
    </div>
    <details class="collect-danger">
      <summary>Thao tác nguy hiểm<span>Xoá sạch thư viện phim và thu thập lại</span></summary>
      <div class="collect-danger__body">
        <p>Các thao tác dưới đây sẽ xoá sạch dữ liệu phim. Khi chuyển trang chính, vui lòng xác nhận cách xử lý thư viện phim cũ và ánh xạ danh mục trước.</p>
        <div class="admin-toolbar__group">
          <UiButton variant="danger" icon="delete" @click="openDanger('clear')">Xoá sạch phim</UiButton>
          <UiButton variant="danger" icon="refresh" @click="openDanger('zero')">Xoá sạch và thu thập lại</UiButton>
        </div>
      </div>
    </details>

    <!-- 添加 / 修改采集站 -->
    <UiDialog v-model="siteDialog.open" :title="siteDialog.isEdit ? 'Sửa thông tin trang nguồn' : 'Thêm trang thu thập'" width="620px">
      <UiField label="Tên nguồn *">
        <label class="ui-control" :class="{ 'collect-control--invalid': siteErrors.name }">
          <input ref="siteNameInput" v-model="site.name" class="ui-control__native" placeholder="Nhập tên trang thu thập"
                 aria-label="Tên nguồn" aria-required="true" :aria-invalid="!!siteErrors.name"
                 :aria-describedby="siteErrors.name ? 'collect-name-error' : undefined"
                 @input="site.name.trim() && (siteErrors.name = '')"/>
        </label>
        <p v-if="siteErrors.name" id="collect-name-error" class="collect-field-error" role="alert">{{ siteErrors.name }}</p>
      </UiField>
      <UiField label="Địa chỉ giao diện *">
        <label class="ui-control" :class="{ 'collect-control--invalid': siteErrors.uri }">
          <input ref="siteUriInput" v-model="site.uri" class="ui-control__native" placeholder="Liên kết thu thập nguồn, trang này chỉ thu thập nguồn tổng hợp hoặc nguồn m3u8"
                 aria-label="Địa chỉ giao diện" aria-required="true" :aria-invalid="!!siteErrors.uri"
                 :aria-describedby="siteErrors.uri ? 'collect-uri-error' : undefined"
                 @input="site.uri.trim() && (siteErrors.uri = '')"/>
        </label>
        <p v-if="siteErrors.uri" id="collect-uri-error" class="collect-field-error" role="alert">{{ siteErrors.uri }}</p>
      </UiField>
      <UiField label="Khoảng thời gian giãn cách" hint="Khoảng cách giữa các yêu cầu thu thập, 0 nghĩa là không giới hạn">
        <UiNumber v-model="site.interval" :min="0" :step="100" unit="ms"/>
      </UiField>
      <UiField label="Loại giao diện">
        <UiRadioGroup v-model="site.resultModel" :options="resultModels"/>
      </UiField>
      <UiField label="Loại nguồn">
        <UiRadioGroup v-model="site.collectType" :options="collectTypes"/>
      </UiField>
      <UiField label="Trọng số trang" hint="Tại một thời điểm chỉ có thể có một trang thu thập chính">
        <UiRadioGroup v-model="site.grade" :options="grades" @change="restrict"/>
      </UiField>
      <UiField label="Đồng bộ hình ảnh" hint="Chỉ trang chính mới bật được">
        <UiSwitch v-model="site.syncPictures" :disabled="site.grade != 0" active-text="Bật" inactive-text="Tắt"/>
      </UiField>
      <UiField label="Có bật hay không">
        <UiSwitch v-model="site.state" active-text="Bật" inactive-text="Tắt"/>
      </UiField>
      <template #footer>
        <UiButton :loading="busy.test" @click="apiTest">Kiểm tra giao diện</UiButton>
        <span class="grow"/>
        <UiButton @click="siteDialog.open = false">Huỷ</UiButton>
        <UiButton variant="primary" :loading="busy.save" @click="saveSite">{{ siteDialog.isEdit ? 'Lưu' : 'Thêm' }}</UiButton>
      </template>
    </UiDialog>

    <!-- 一键采集 -->
    <UiDialog v-model="batch.open" title="Thu thập một chạm nhiều trang nguồn" width="480px">
      <UiField label="Trang thực thi">
        <UiSelect v-model="batch.ids" :options="options" label-key="name" value-key="id" multiple :max-tags="3"
                  placeholder="Chọn trang cần thu thập"/>
      </UiField>
      <UiField label="Thời lượng thu thập" hint="Thu thập phim được cập nhật trong x giờ gần nhất, số âm nghĩa là thu thập tất cả">
        <UiNumber v-model="batch.time" :step="1" unit="giờ"/>
      </UiField>
      <template #footer>
        <UiButton @click="batch.open = false">Huỷ</UiButton>
        <UiButton variant="primary" :disabled="!batch.ids.length" @click="startBatchCollect">Xác nhận thực thi</UiButton>
      </template>
    </UiDialog>

    <!-- 采集站分类映射 -->
    <UiDialog v-model="mapping.open" :title="`Ánh xạ danh mục · ${mapping.name}`" width="760px">
      <div v-if="mapping.loading" class="map-empty subtle">Đang lấy danh mục của trang thu thập…</div>
      <template v-else-if="mapping.data">
        <p v-if="mapping.data.warning" class="map-note map-note--warn">{{ mapping.data.warning }}</p>
        <p v-if="mapping.data.grade == 1" class="map-note">
          Trang này là <b>trang phụ</b>, chỉ thu thập địa chỉ phát, danh mục phim lấy theo trang chính, vì vậy chỉ cài đặt “Không thu thập” mới có hiệu lực.
        </p>
        <template v-else>
          <p v-if="!mapping.data.local.length" class="map-note map-note--warn">
            Trang này chưa có danh mục phim. Bạn có thể dùng ngay danh mục của trang thu thập đó để khởi tạo danh mục của trang này, sau đó điều chỉnh ánh xạ theo nhu cầu.
          </p>
          <p v-else class="map-note">
            “Khớp tự động” đối chiếu theo tên với danh mục của trang này (ví dụ “Hành động” và “Phim hành động” được coi là cùng một danh mục). Nếu không khớp được danh mục nào của trang này, hoặc danh mục tương ứng đã bị ẩn,
            phim thuộc danh mục đó sẽ không được lưu vào kho. Danh mục cấp một được đặt “Không thu thập” thì toàn bộ danh mục con bên dưới cũng không thu thập.
          </p>
        </template>
        <p v-if="!mapping.data.saved" class="map-note subtle">Trang này chưa từng lưu ánh xạ, hiện đang là kết quả khớp tự động, sau khi lưu sẽ thu thập theo từng danh mục.</p>

        <div v-if="mapping.data.remote.length" class="map-toolbar">
          <span class="subtle">Tổng {{ mapping.data.remote.length }} danh mục, thu thập {{ collectCount }} danh mục</span>
          <span class="grow"/>
          <UiButton size="sm" @click="setAllSkip(false)">Thu thập tất cả</UiButton>
          <UiButton size="sm" @click="setAllSkip(true)">Không thu thập tất cả</UiButton>
        </div>
        <UiTable :columns="mapColumns" :data="mapping.data.remote" row-key="remoteId" max-height="52vh"
                 empty-text="Trang thu thập không trả về danh mục nào">
          <template #cell-remoteName="{ row }">
            <span class="map-name" :class="{ 'map-name--child': isChild(row), 'is-off': isOff(row) }">
              {{ row.remoteName }}
              <span class="admin-mono subtle map-id">#{{ row.remoteId }}</span>
              <UiTag v-if="row.new" type="info">Thêm mới</UiTag>
            </span>
          </template>
          <template #cell-localId="{ row }">
            <span v-if="mapping.data!.grade == 1" class="subtle">Lấy theo trang chính</span>
            <span v-else-if="!row.leaf" class="subtle">Ánh xạ theo danh mục con</span>
            <span v-else class="map-local">
              <UiSelect v-model="row.localId" :options="rowOptions(row)" size="sm" filterable :disabled="isOff(row)"/>
              <UiTag v-if="!isOff(row) && unmapped(row)" type="warning">Không lưu vào kho</UiTag>
            </span>
          </template>
          <template #cell-skip="{ row }">
            <UiSwitch v-if="parentSkipped(row)" :model-value="true" disabled title="Danh mục cấp trên đã được đặt không thu thập"/>
            <UiSwitch v-else v-model="row.skip"/>
          </template>
        </UiTable>
      </template>
      <div v-else class="map-empty subtle">{{ mapping.error || 'Chưa có dữ liệu' }}</div>
      <template #footer>
        <UiButton v-if="mapping.data && mapping.data.grade == 0 && !mapping.data.local.length" icon="layers"
                  :loading="mapping.initing" @click="initLocalCategory">Dùng danh mục của trang đó để khởi tạo danh mục của trang này</UiButton>
        <span class="grow"/>
        <UiButton @click="mapping.open = false">Huỷ</UiButton>
        <UiButton variant="primary" :loading="mapping.saving" :disabled="!mapping.data?.remote.length"
                  @click="saveMapping">Lưu ánh xạ</UiButton>
      </template>
    </UiDialog>

    <!-- 危险操作: 需要输入密码 -->
    <UiDialog v-model="danger.open" :title="danger.mode === 'clear' ? 'Xoá toàn bộ dữ liệu phim' : 'Xoá dữ liệu phim và thu thập lại'"
              width="460px" @close="danger.password = ''">
      <p class="danger-tip">
        {{ danger.mode === 'clear' ? 'Sẽ xoá toàn bộ phim đã thu thập, thao tác này không thể hoàn tác.' : 'Sẽ xoá toàn bộ phim đã thu thập, sau đó thu thập lại toàn bộ từ các trang thu thập đã bật.' }}
      </p>
      <form id="danger-form" @submit.prevent="runDanger">
        <UiField label="Xác nhận mật khẩu">
          <UiInput v-model="danger.password" type="password" autocomplete="current-password" placeholder="Nhập mật khẩu tài khoản hiện tại"/>
        </UiField>
      </form>
      <template #footer>
        <UiButton @click="danger.open = false">Huỷ</UiButton>
        <UiButton variant="danger" native-type="submit" form="danger-form">Xác nhận thực thi</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import {
  UiButton, UiDialog, UiField, UiIcon, UiInput, UiNumber, UiPageHead, UiRadioGroup, UiSelect, UiSwitch, UiTable, UiTag,
} from '@/components/ui'
import type { UiColumn } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'name', label: 'Tên nguồn' },
  { key: 'uri', label: 'Trang nguồn', minWidth: '200px' },
  { key: 'resultModel', label: 'Loại dữ liệu', align: 'center' },
  { key: 'collectType', label: 'Loại nguồn', align: 'center' },
  { key: 'grade', label: 'Trọng số trang', align: 'center' },
  { key: 'interval', label: 'Giãn cách thu thập', align: 'center' },
  { key: 'syncPictures', label: 'Đồng bộ hình ảnh', align: 'center' },
  { key: 'state', label: 'Bật', align: 'center' },
  { key: 'cd', label: 'Phương thức thu thập', minWidth: '120px' },
  { key: 'actions', label: 'Thao tác', align: 'center' },
]

const collectDuration = [
  { value: 24, label: 'Thu thập hôm nay' },
  { value: 24 * 7, label: 'Thu thập tuần này' },
  { value: -1, label: 'Thu thập tất cả' },
]
const resultModels = [
  { label: 'JSON', value: 0 },
  { label: 'XML', value: 1 },
]
const COLLECT_TYPES = ['Video', 'Bài viết', 'Diễn viên', 'Nhân vật', 'Trang web']
const collectTypes = COLLECT_TYPES.map((label, value) => ({ label, value, disabled: value !== 0 }))
const grades = [
  { label: 'Trang chính', value: 0 },
  { label: 'Trang phụ', value: 1 },
]
const typeText = (t: number) => COLLECT_TYPES[t] ?? 'Không rõ'

const loading = ref(false)
const siteList = ref<any[]>([])
const options = ref<any[]>([])
const busy = reactive({ test: false, save: false })
const hasMaster = computed(() => siteList.value.some((s) => s.grade == 0 && s.state))

// ---------------------------- 列表 ----------------------------
const getCollectList = () => {
  loading.value = true
  ApiGet('/manage/collect/list').then((resp: any) => {
    if (resp.code === 0) {
      // 保留用户已选的采集方式, 刷新列表时不重置
      const prev = new Map(siteList.value.map((s) => [s.id, s.cd]))
      siteList.value = (resp.data || []).map((item: any) => ({ ...item, cd: prev.get(item.id) ?? 24 }))
    } else {
      toast.error(resp.msg)
    }
  }).finally(() => (loading.value = false))
}

const startTask = async (row: any) => {
  if (siteBusy(row.id)) return
  starting.value.add(row.id)
  try {
    const resp = await ApiPost('/manage/spider/start', { id: row.id, time: row.cd, batch: false })
    if (toast.result(resp)) {
      getCollectList()
      watchProgress([row.id])
      await fetchProgress()
    }
  } catch {
    // 请求层已提示网络错误
  } finally {
    starting.value.delete(row.id)
  }
}

// ---------------------------- 采集进度 ----------------------------
type Task = {
  id: string, taskToken?: string, name: string, hour: number,
  status: 'running' | 'stopping' | 'stopped' | 'success' | 'partial' | 'failed', stage: string,
  total: number, done: number, failed: number, skipped: number, message: string, startAt: number, endAt: number,
}
const STATUS: Record<string, { text: string, tag: 'accent' | 'success' | 'warning' | 'danger' }> = {
  running: { text: 'Đang thu thập', tag: 'accent' },
  stopping: { text: 'Đang dừng', tag: 'warning' },
  stopped: { text: 'Đã dừng', tag: 'accent' },
  success: { text: 'Đã hoàn tất', tag: 'success' },
  partial: { text: 'Thất bại một phần', tag: 'warning' },
  failed: { text: 'Thất bại', tag: 'danger' },
}
const tasks = ref<Task[]>([])
const isActive = (t: Task) => t.status === 'running' || t.status === 'stopping'
// 有 token 时绝不降级到 startAt，避免同一秒重开任务时混淆轮次。
const taskKey = (t: Task) => JSON.stringify([t.id, t.taskToken ? 'token' : 'startAt', t.taskToken || t.startAt])
const sameTask = (a: Task, b: Task) => taskKey(a) === taskKey(b)
const starting = ref(new Set<string>())
const stopPending = ref(new Set<string>())
const siteBusy = (id: string) => starting.value.has(id) || tasks.value.some((t) => t.id === id && isActive(t))
const runningCount = computed(() => tasks.value.filter(isActive).length)
const now = ref(Date.now())
let pollTimer: ReturnType<typeof setTimeout> | null = null
let pollGeneration = 0
let progressVersion = 0
let disposed = false
// 记录上一轮仍在执行的任务轮次，用于判断任务何时结束并弹出提醒。
let lastRunning = new Set<string>()
// 首次轮询前就结束也能提醒；排除启动前的旧任务，兼容旧进度的 startAt。
const started = new Map<string, { since: number, previousKey?: string }>()

const hourText = (h: number) => (h < 0 ? 'Thu thập toàn bộ' : `${h} giờ gần nhất`)
const percent = (t: Task) => (t.total > 0 ? Math.min(100, Math.round(((t.done + t.failed) / t.total) * 100)) : 0)
const barPart = (t: Task, n: number) => (t.total > 0 ? Math.min(100, (n / t.total) * 100) : 0)
const elapsed = (t: Task) => {
  const end = t.endAt ? t.endAt * 1000 : now.value
  const s = Math.max(0, Math.round((end - t.startAt * 1000) / 1000))
  return s < 60 ? `${s}s` : `${Math.floor(s / 60)}m${String(s % 60).padStart(2, '0')}s`
}

const notifyFinished = (list: Task[]) => {
  for (const t of list) {
    const pending = started.get(t.id)
    const fresh = pending !== undefined && t.startAt >= pending.since && taskKey(t) !== pending.previousKey
    if (fresh) started.delete(t.id)
    if (isActive(t)) continue
    if (!fresh && !lastRunning.has(taskKey(t))) continue
    if (t.status === 'success') toast.success(`“${t.name}” thu thập hoàn tất, tổng ${t.done} trang`, 4000)
    else if (t.status === 'stopped') toast.info(`“${t.name}” lần thu thập này đã dừng, dữ liệu đã thu thập được giữ lại`, 4000)
    else if (t.status === 'partial') toast.warning(`“${t.name}” thu thập hoàn tất, ${t.failed} trang thất bại`, 6000)
    else toast.error(`“${t.name}” thu thập thất bại: ${t.message}`, 8000)
  }
  lastRunning = new Set(list.filter(isActive).map(taskKey))
}

const fetchProgress = () => {
  const version = ++progressVersion
  return ApiGet('/manage/spider/progress').then((resp: any) => {
    if (disposed || version !== progressVersion || resp.code !== 0) return
    const list: Task[] = resp.data || []
    notifyFinished(list)
    tasks.value = list
    now.value = Date.now()
    list.forEach(scheduleAutoClose)
  }).catch(() => {
    // 请求层已提示网络错误；保留当前任务，下一轮继续刷新。
  })
}

const stopTask = async (t: Task) => {
  const key = taskKey(t)
  if (t.status !== 'running' || stopPending.value.has(key)) return
  if (!t.taskToken) return toast.warning('Thiếu mã định danh tác vụ, vui lòng làm mới tiến trình rồi mới dừng')
  stopPending.value.add(key)
  try {
    if (!(await confirm({
      title: 'Dừng lần thu thập này',
      message: `Xác nhận dừng lần thu thập này của “${t.name}”? Dữ liệu đã thu thập sẽ được giữ lại, việc dừng cần chờ các trang đang xử lý hoàn tất. Tác vụ này sau khi dừng không thể khôi phục, bạn có thể bắt đầu thu thập lại; thao tác này không tắt trang và không ảnh hưởng các lần thu thập định kỳ sau này.`,
      confirmText: 'Dừng lần thu thập này', danger: true,
    }))) return
    const current = tasks.value.find((x) => sameTask(x, t))
    if (!current || current.status !== 'running') return
    const resp: any = await ApiPost('/manage/spider/stop', { id: t.id, taskToken: t.taskToken })
    if (resp.code !== 0) {
      toast.error(resp.msg)
      watchProgress()
      return
    }
    // 使停止前发出的进度响应失效；只更新本轮，绝不覆盖新任务或终态。
    ++progressVersion
    const latest = tasks.value.find((x) => sameTask(x, t))
    if (latest?.status === 'running') latest.status = 'stopping'
    toast.info('Đã gửi yêu cầu dừng, đang chờ các trang đang xử lý hoàn tất')
    watchProgress()
  } catch {
    // 网络失败也刷新进度，停止请求可能已由后端接收。
    watchProgress()
  } finally {
    stopPending.value.delete(key)
  }
}

// 关闭已结束的任务进度；无 token 的旧进度不发送不安全的站点级删除请求。
const removeTask = (t: Task) => {
  const current = tasks.value.find((x) => sameTask(x, t))
  if (!current || isActive(current)) return
  if (!t.taskToken) return toast.warning('Thiếu mã định danh tác vụ, vui lòng làm mới tiến trình rồi mới đóng')
  ApiGet('/manage/spider/progress/del', { id: t.id, taskToken: t.taskToken }).then((resp: any) => {
    if (resp.code !== 0) return toast.error(resp.msg)
    ++progressVersion
    tasks.value = tasks.value.filter((x) => !sameTask(x, t))
  }).catch(() => {
    // 请求层已提示网络错误
  })
}

// 仅成功任务自动关闭；停止、失败或部分失败的任务保留，由用户手动关闭。
const AUTO_CLOSE_MS = 5000
const autoClose = new Map<string, ReturnType<typeof setTimeout>>()
const scheduleAutoClose = (t: Task) => {
  const key = taskKey(t)
  if (t.status !== 'success' || !t.taskToken || !t.endAt || autoClose.has(key)) return
  const wait = Math.max(0, AUTO_CLOSE_MS - (Date.now() - t.endAt * 1000))
  autoClose.set(key, setTimeout(() => {
    const cur = tasks.value.find((x) => x.id === t.id)
    if (cur && sameTask(cur, t) && cur.status === 'success') removeTask(cur)
  }, wait))
}

// 有任务执行时每 2 秒刷新一次进度, 全部结束后停止轮询
const watchProgress = (ids: string[] = []) => {
  if (disposed) return
  const generation = ++pollGeneration
  const since = Math.floor(Date.now() / 1000) - 2
  ids.forEach((id) => {
    const previous = tasks.value.find((t) => t.id === id)
    started.set(id, { since, previousKey: previous ? taskKey(previous) : undefined })
  })
  if (pollTimer) clearTimeout(pollTimer)
  const tick = () => {
    fetchProgress().finally(() => {
      if (disposed || generation !== pollGeneration) return
      pollTimer = runningCount.value > 0 ? setTimeout(tick, 2000) : null
    })
  }
  // 稍作延迟, 让后台任务先登记进度
  pollTimer = setTimeout(tick, 400)
}

onBeforeUnmount(() => {
  disposed = true
  ++pollGeneration
  ++progressVersion
  if (pollTimer) clearTimeout(pollTimer)
  autoClose.forEach((timer) => clearTimeout(timer))
})

// ---------------------------- 分类映射 ----------------------------
type RemoteRule = {
  remoteId: number, remotePid: number, remoteName: string, localId: number, skip: boolean,
  autoId: number, leaf: boolean, new: boolean,
}
type LocalCategory = { id: number, pid: number, name: string, label: string, show: boolean }
type MappingData = {
  sourceId: string, grade: number, saved: boolean, updatedAt: number, warning: string,
  remote: RemoteRule[], local: LocalCategory[],
}
const mapColumns: UiColumn[] = [
  { key: 'remoteName', label: 'Danh mục trang thu thập', minWidth: '180px' },
  { key: 'localId', label: 'Danh mục trang này', minWidth: '260px' },
  { key: 'skip', label: 'Không thu thập', align: 'center' },
]
const mapping = reactive({
  open: false, id: '', name: '', loading: false, saving: false, initing: false, error: '',
  data: null as MappingData | null,
})
// 每行的下拉选项在加载时生成一次, 避免每次渲染重新创建
const optionCache = new Map<number, { value: number, label: string }[]>()

const byRemoteId = computed(() => new Map((mapping.data?.remote ?? []).map((r) => [r.remoteId, r])))
const localById = computed(() => new Map((mapping.data?.local ?? []).map((c) => [c.id, c])))
const isChild = (r: RemoteRule) => r.remotePid !== 0 && r.remotePid !== r.remoteId && byRemoteId.value.has(r.remotePid)
const parentSkipped = (r: RemoteRule) => isChild(r) && !!byRemoteId.value.get(r.remotePid)?.skip
const isOff = (r: RemoteRule) => r.skip || parentSkipped(r)
// 主站末级分类没有对应到可见的本站分类时, 影片不会入库
const unmapped = (r: RemoteRule) => {
  const c = localById.value.get(r.localId || r.autoId)
  return !c || !c.show
}
const collectCount = computed(() => (mapping.data?.remote ?? []).filter((r) => r.leaf && !isOff(r)).length)

const rowOptions = (r: RemoteRule) => {
  let list = optionCache.get(r.remoteId)
  if (!list) {
    const local = mapping.data?.local ?? []
    const auto = localById.value.get(r.autoId)
    list = [
      { value: 0, label: auto ? `Khớp tự động: ${auto.label}${auto.show ? '' : ' (đã ẩn)'}` : 'Khớp tự động: không khớp được' },
      ...local.map((c) => ({ value: c.id, label: c.show ? c.label : `${c.label} (đã ẩn)` })),
    ]
    optionCache.set(r.remoteId, list)
  }
  return list
}

const setAllSkip = (skip: boolean) => mapping.data?.remote.forEach((r) => (r.skip = skip))

const loadMapping = () => {
  mapping.loading = true
  mapping.error = ''
  optionCache.clear()
  return ApiGet('/manage/collect/category', { id: mapping.id }).then((resp: any) => {
    if (resp.code === 0) {
      mapping.data = resp.data
    } else {
      mapping.data = null
      mapping.error = resp.msg
      toast.error(resp.msg)
    }
  }).finally(() => (mapping.loading = false))
}

const openMapping = (row: any) => {
  mapping.id = row.id
  mapping.name = row.name
  mapping.data = null
  mapping.open = true
  loadMapping()
}

const initLocalCategory = () => {
  mapping.initing = true
  ApiGet('/manage/collect/category/init', { id: mapping.id }).then((resp: any) => {
    if (toast.result(resp)) loadMapping()
  }).finally(() => (mapping.initing = false))
}

const saveMapping = () => {
  if (!mapping.data) return
  const rules = mapping.data.remote.map(({ remoteId, remotePid, remoteName, localId, skip }) =>
    ({ remoteId, remotePid, remoteName, localId: localId || 0, skip }))
  mapping.saving = true
  ApiPost('/manage/collect/category/save', { id: mapping.id, rules }).then((resp: any) => {
    if (toast.result(resp)) mapping.open = false
  }).finally(() => (mapping.saving = false))
}

const changeSourceState = (row: any) => {
  ApiPost('/manage/collect/change', { id: row.id, state: row.state, syncPictures: row.syncPictures }).then((resp: any) => {
    toast.result(resp)
    getCollectList()
  })
}

const delSourceSite = async (row: any) => {
  if (!(await confirm({ title: 'Xoá trang thu thập', message: `Xác nhận xoá trang thu thập “${row.name}”?`, danger: true, confirmText: 'Xoá' }))) return
  ApiGet('/manage/collect/del', { id: row.id }).then((resp: any) => {
    if (toast.result(resp)) getCollectList()
  })
}

// ---------------------------- 添加 / 修改 ----------------------------
const blankSite = () => ({
  id: '', name: '', uri: '', resultModel: 0, grade: 1, collectType: 0, syncPictures: false, state: false, interval: 0,
})
const site = ref<any>(blankSite())
const siteDialog = reactive({ open: false, isEdit: false })
const siteErrors = reactive({ name: '', uri: '' })
const siteNameInput = ref<HTMLInputElement>()
const siteUriInput = ref<HTMLInputElement>()
const resetSiteErrors = () => { siteErrors.name = ''; siteErrors.uri = '' }

const openAdd = () => {
  resetSiteErrors()
  site.value = blankSite()
  siteDialog.isEdit = false
  siteDialog.open = true
}

const openEdit = (id: string) => {
  ApiGet('/manage/collect/find', { id }).then((resp: any) => {
    if (resp.code === 0) {
      resetSiteErrors()
      site.value = { ...blankSite(), ...resp.data }
      siteDialog.isEdit = true
      siteDialog.open = true
    } else {
      toast.error(resp.msg)
    }
  })
}

// 只有主站点才能开启图片同步
const restrict = () => {
  site.value.syncPictures = site.value.syncPictures && site.value.grade == 0
}

const apiTest = () => {
  busy.test = true
  ApiPost('/manage/collect/test', site.value).then((resp: any) => toast.result(resp)).finally(() => (busy.test = false))
}

const saveSite = () => {
  siteErrors.name = site.value.name.trim() ? '' : 'Vui lòng nhập tên trang thu thập'
  siteErrors.uri = site.value.uri.trim() ? '' : 'Vui lòng nhập địa chỉ giao diện thu thập'
  if (siteErrors.name || siteErrors.uri) {
    const input = siteErrors.name ? siteNameInput.value : siteUriInput.value
    input?.focus()
    return
  }
  const url = siteDialog.isEdit ? '/manage/collect/update' : '/manage/collect/add'
  const payload = { ...site.value }
  if (!siteDialog.isEdit) delete payload.id
  busy.save = true
  ApiPost(url, payload).then((resp: any) => {
    if (toast.result(resp)) {
      siteDialog.open = false
      getCollectList()
    }
  }).finally(() => (busy.save = false))
}

// ---------------------------- 一键采集 ----------------------------
const batch = reactive({ open: false, ids: [] as string[], time: 0 })

const openBatch = () => {
  batch.ids = []
  batch.time = 0
  batch.open = true
  ApiGet('/manage/collect/options').then((resp: any) => {
    if (resp.code === 0) options.value = resp.data || []
    else toast.error(resp.msg)
  })
}

const startBatchCollect = async () => {
  const ids = [...batch.ids]
  if (!ids.length) return
  if (ids.some(siteBusy)) return toast.warning('Trang đã chọn có tác vụ đang thu thập hoặc đang dừng, vui lòng chờ kết thúc rồi thử lại')
  ids.forEach((id) => starting.value.add(id))
  try {
    const resp = await ApiPost('/manage/spider/start', { ids, time: batch.time, batch: true })
    if (toast.result(resp)) {
      batch.open = false
      getCollectList()
      watchProgress(ids)
      await fetchProgress()
    }
  } catch {
    // 请求层已提示网络错误
  } finally {
    ids.forEach((id) => starting.value.delete(id))
  }
}

// ---------------------------- 清空 / 重新采集 ----------------------------
const danger = reactive({ open: false, mode: 'clear' as 'clear' | 'zero', password: '' })

const openDanger = (mode: 'clear' | 'zero') => {
  danger.mode = mode
  danger.password = ''
  danger.open = true
}

const runDanger = () => {
  if (!danger.password) return toast.error('Thao tác thất bại, vui lòng nhập mật khẩu tài khoản')
  const url = danger.mode === 'clear' ? '/manage/spider/clear' : '/manage/spider/zero'
  ApiGet(url, { password: danger.password }).then((resp: any) => {
    if (toast.result(resp)) {
      danger.open = false
      if (danger.mode === 'zero') watchProgress(siteList.value.filter((s) => s.state).map((s) => s.id))
    }
    danger.password = ''
  })
}

onMounted(() => {
  getCollectList()
  // 进入页面时恢复展示仍在执行或刚结束的采集任务
  watchProgress()
})
</script>

<style scoped>
.collect-control--invalid { border-color: var(--danger); }
.collect-control--invalid:focus-within { border-color: var(--danger); box-shadow: 0 0 0 3px color-mix(in srgb, var(--danger) 12%, transparent); }
.collect-field-error { color: var(--danger); font-size: 12px; line-height: 1.6; }
.collect-guide { margin-bottom: 18px; padding: 11px 14px; border-radius: var(--r-sm); background: var(--surface); font-size: 13px; color: var(--fg-muted); }
.collect-guide summary { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; cursor: pointer; list-style: none; }
.collect-guide summary::after { content: '+'; margin-left: auto; color: var(--fg-subtle); }
.collect-guide[open] summary::after { content: '−'; }
.collect-guide__hint { color: var(--fg-subtle); font-size: 12px; }
.collect-guide p { padding-top: 10px; line-height: 1.7; }
.collect-danger { margin-top: 28px; padding-top: 16px; border-top: 1px solid var(--line); font-size: 13px; }
.collect-danger summary { cursor: pointer; color: var(--danger); }
.collect-danger summary span { margin-left: 10px; font-size: 12px; color: var(--fg-subtle); }
.collect-danger__body { display: flex; flex-direction: column; align-items: flex-start; gap: 12px; padding-top: 12px; }
.collect-danger__body p { color: var(--fg-subtle); font-size: 12px; line-height: 1.7; }
.site-name {
  font-weight: 600;
  color: var(--fg);
}

.site-uri {
  max-width: 260px;
  color: var(--fg-subtle);
}

.site-uri:hover {
  color: var(--accent);
}

.tip {
  font-size: 12.5px;
}

.grow {
  flex: 1 1 auto;
}

.tasks {
  display: grid;
  gap: .6rem;
  margin-bottom: 1.25rem;
}

.tasks__head {
  display: flex;
  align-items: baseline;
  gap: .75rem;
}

.tasks__title {
  font-size: 14px;
  font-weight: 600;
  color: var(--fg);
}

.tasks__hint {
  font-size: 12px;
}

.task {
  padding: .75rem 1rem;
  border: 1px solid var(--line);
  border-radius: var(--r-md);
  background: var(--bg-elevated);
}

.task--failed {
  border-color: color-mix(in srgb, var(--danger) 35%, transparent);
}

.task--partial {
  border-color: color-mix(in srgb, var(--warning) 35%, transparent);
}

.task__row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .4rem .75rem;
  font-size: 13px;
}

.task__name {
  font-weight: 600;
  color: var(--fg);
}

.task__stage,
.task__time {
  font-size: 12px;
}

.task__count {
  font-size: 12.5px;
  color: var(--fg-muted);
}

.task__bar {
  display: flex;
  height: 6px;
  margin-top: .6rem;
  overflow: hidden;
  border-radius: var(--r-full);
  background: var(--surface-2);
}

.task__bar-ok,
.task__bar-fail {
  height: 100%;
  transition: width .4s var(--ease);
}

.task__bar-ok {
  background: var(--accent);
}

.task--success .task__bar-ok {
  background: var(--success);
}

.task__bar-fail {
  background: var(--danger);
}

.task__msg {
  margin-top: .5rem;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--danger);
  word-break: break-all;
}

.task--partial .task__msg {
  color: var(--warning);
}

.task__msg--ok {
  color: var(--fg-subtle);
}

.task__close {
  display: inline-grid;
  place-items: center;
  width: 24px;
  height: 24px;
  margin-right: -.35rem;
  color: var(--fg-subtle);
  border: 0;
  border-radius: var(--r-sm);
  background: transparent;
  cursor: pointer;
}

.task__close:hover {
  color: var(--fg);
  background: var(--surface-2);
}

.task__close:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.map-note {
  margin-bottom: .75rem;
  padding: .6rem .8rem;
  font-size: 12.5px;
  line-height: 1.6;
  border-radius: var(--r-sm);
  background: var(--surface-2);
}

.map-note--warn {
  color: var(--warning);
  background: color-mix(in srgb, var(--warning) 8%, transparent);
}

.map-toolbar {
  display: flex;
  align-items: center;
  gap: .5rem;
  margin-bottom: .6rem;
  font-size: 12.5px;
}

.map-name {
  display: inline-flex;
  align-items: center;
  gap: .4rem;
  font-weight: 600;
  color: var(--fg);
}

.map-name--child {
  padding-left: 1.25rem;
  font-weight: 400;
}

.map-name.is-off {
  color: var(--fg-subtle);
  text-decoration: line-through;
}

.map-id {
  font-size: 11.5px;
  font-weight: 400;
}

.map-local {
  display: flex;
  align-items: center;
  gap: .5rem;
}

.map-local > :first-child {
  flex: 1 1 auto;
  min-width: 0;
}

.map-empty {
  padding: 2.5rem 0;
  text-align: center;
  font-size: 13px;
}

.master-tip {
  display: flex;
  align-items: flex-start;
  gap: .5rem;
  margin-bottom: 1.25rem;
  padding: .7rem .9rem;
  font-size: 13px;
  line-height: 1.6;
  color: var(--warning);
  border: 1px solid color-mix(in srgb, var(--warning) 30%, transparent);
  border-radius: var(--r-md);
  background: color-mix(in srgb, var(--warning) 8%, transparent);
}

.master-tip .ui-icon {
  margin-top: .2rem;
}

.danger-tip {
  margin-bottom: 1rem;
  padding: .65rem .85rem;
  font-size: 13px;
  color: var(--danger);
  border-radius: var(--r-sm);
  background: color-mix(in srgb, var(--danger) 8%, transparent);
}
</style>
