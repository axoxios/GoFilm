<template>
  <div class="page">
    <UiPageHead title="Quản lý người dùng"/>
    <form class="panel admin-filters admin-filters--users" @submit.prevent="search">
      <UiInput v-model="filters.keyword" icon="search" placeholder="Tìm tên người dùng, biệt danh hoặc email" aria-label="Tìm kiếm người dùng" clearable/>
      <UiSelect v-model="filters.role" :options="roleOptions" placeholder="Tất cả vai trò" aria-label="Vai trò người dùng" clearable/>
      <UiSelect v-model="filters.status" :options="statusOptions" placeholder="Tất cả trạng thái" aria-label="Trạng thái người dùng" clearable/>
      <div class="admin-filters__actions">
        <UiButton variant="primary" icon="search" native-type="submit">Truy vấn</UiButton>
        <UiButton @click="reset">Đặt lại</UiButton>
      </div>
    </form>
    <div v-if="failed" class="admin-error" role="alert"><span>Tải danh sách người dùng thất bại, vui lòng thử lại.</span><UiButton size="sm" @click="load">Tải lại</UiButton></div>
    <div class="admin-list-head"><span class="admin-list-head__title">Danh sách người dùng<span class="admin-list-head__count">Tổng {{ page.total }} người</span></span></div>
    <UiTable :columns="columns" :data="list" row-key="id" :loading="loading" empty-text="Không có người dùng nào phù hợp">
      <template #cell-userName="{ row }">
        <strong>{{ row.userName }}</strong><span v-if="row.id === authState.user?.id" class="subtle">(tài khoản hiện tại)</span>
      </template>
      <template #cell-role="{ row }"><UiTag>{{ row.role === 'admin' ? 'Quản trị viên' : 'Người dùng thường' }}</UiTag></template>
      <template #cell-status="{ row }"><UiTag :type="row.status === 0 ? 'success' : 'danger'">{{ row.status === 0 ? 'Bình thường' : 'Đã tắt' }}</UiTag></template>
      <template #cell-createdAt="{ row }">{{ dateText(row.createdAt) }}</template>
      <template #cell-actions="{ row }">
        <span class="admin-actions">
          <UiButton size="sm" @click="openEdit(row)">Chỉnh sửa</UiButton>
          <UiButton size="sm" :variant="row.status === 0 ? 'danger' : 'success'" :loading="busy === row.id"
                    :disabled="busy !== null || (row.id === authState.user?.id && row.status === 0)"
                    :title="row.id === authState.user?.id ? 'Không thể tắt tài khoản đang đăng nhập' : ''" @click="changeStatus(row)">
            {{ row.status === 0 ? 'Tắt' : 'Bật' }}
          </UiButton>
          <UiButton size="sm" variant="danger" :disabled="busy !== null || row.id === authState.user?.id"
                    :title="row.id === authState.user?.id ? 'Không thể xoá tài khoản đang đăng nhập' : 'Xoá người dùng'" @click="removeUser(row)">Xoá</UiButton>
        </span>
      </template>
    </UiTable>
    <div class="admin-toolbar">
      <span class="subtle">Không thể tắt hoặc xoá chính mình và quản trị viên khả dụng cuối cùng</span>
      <UiPagination v-model:current="page.current" v-model:page-size="page.pageSize" :total="page.total"
                    :page-sizes="[10, 20, 50]" jumper @change="load"/>
    </div>
    <p class="admin-note">Tắt người dùng sẽ thu hồi ngay thông tin xác thực đăng nhập; sau khi bật lại, người dùng cần đăng nhập lại.</p>

    <UiDialog v-model="edit.open" title="Chỉnh sửa người dùng" width="480px">
      <UiField label="Tên người dùng"><UiInput :model-value="edit.userName" disabled/></UiField>
      <UiField label="Biệt danh" hint="Tối đa 20 ký tự, để trống sẽ dùng tên người dùng">
        <UiInput v-model="edit.nickName" placeholder="Tên hiển thị"/>
      </UiField>
      <UiField label="Email" hint="Có thể dùng để đăng nhập, không được trùng với tên người dùng hoặc email của tài khoản khác">
        <UiInput v-model="edit.email" placeholder="Không bắt buộc" clearable/>
      </UiField>
      <UiField label="Vai trò" :hint="editingSelf ? 'Không thể sửa vai trò của tài khoản đang đăng nhập' : 'Quản trị viên có thể vào trang quản trị và truy cập toàn bộ giao diện quản lý'">
        <UiRadioGroup v-model="edit.role" :options="editRoleOptions"/>
      </UiField>
      <template #footer>
        <UiButton @click="edit.open = false">Huỷ</UiButton>
        <UiButton variant="primary" :loading="edit.loading" @click="saveEdit">Lưu</UiButton>
      </template>
    </UiDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { listManagedUsers, changeManagedUserStatus, deleteManagedUser, updateManagedUser } from '@/api/communityManage'
import type { ManagedUser } from '@/api/communityManage'
import { authState } from '@/utils/token'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { UiButton, UiDialog, UiField, UiInput, UiPageHead, UiPagination, UiRadioGroup, UiSelect, UiTable, UiTag } from '@/components/ui'
import type { UiColumn, UiOption } from '@/components/ui'

const columns: UiColumn[] = [
  { key: 'id', label: 'ID', width: '64px' },
  { key: 'userName', label: 'Tên người dùng', minWidth: '150px' },
  { key: 'nickName', label: 'Biệt danh', minWidth: '120px' },
  { key: 'email', label: 'Email', minWidth: '180px' },
  { key: 'role', label: 'Vai trò' },
  { key: 'status', label: 'Trạng thái' },
  { key: 'createdAt', label: 'Thời gian đăng ký', minWidth: '170px' },
  { key: 'actions', label: 'Thao tác', align: 'center' },
]
const roleOptions = [{ label: 'Quản trị viên', value: 'admin' }, { label: 'Người dùng thường', value: 'member' }]
const statusOptions = [{ label: 'Bình thường', value: 0 }, { label: 'Đã tắt', value: 1 }]
const filters = reactive({ keyword: '', role: '', status: '' as number | string })
let applied = { ...filters }
const page = reactive({ current: 1, pageSize: 10, total: 0, pageCount: 0 })
const list = ref<ManagedUser[]>([])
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
    const resp = await listManagedUsers({
      current: page.current, pageSize: page.pageSize, keyword: applied.keyword.trim(), role: applied.role,
      status: applied.status === '' ? undefined : Number(applied.status),
    })
    if (seq !== sequence) return
    if (resp.code !== 0) {
      toast.error(resp.msg || 'Tải danh sách người dùng thất bại')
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
const search = () => { applied = { ...filters }; page.current = 1; void load() }
const reset = () => { Object.assign(filters, { keyword: '', role: '', status: '' }); search() }
const removeUser = async (user: ManagedUser) => {
  if (busy.value !== null || user.id === authState.user?.id) return
  if (!(await confirm({ title: 'Xoá người dùng', message: `Xác nhận xoá vĩnh viễn người dùng “${user.userName}”? Bình luận, yêu thích, lịch sử xem và thông tin xác thực đăng nhập của người dùng này cũng sẽ bị xoá.`, danger: true, confirmText: 'Xoá' }))) return
  busy.value = user.id
  try {
    const resp = await deleteManagedUser(user.id)
    if (toast.result(resp, 'Đã xoá người dùng')) await load()
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    busy.value = null
  }
}

const changeStatus = async (user: ManagedUser) => {
  if (busy.value !== null) return
  const disabling = user.status === 0
  if (disabling && user.id === authState.user?.id) return
  const action = disabling ? 'Tắt' : 'Bật'
  if (!(await confirm({ title: `${action} người dùng`, message: `Xác nhận ${action} “${user.userName}”? ${disabling ? 'Người dùng này sẽ đăng xuất ngay lập tức.' : 'Người dùng này cần đăng nhập lại.'}`, danger: disabling, confirmText: action }))) return
  if (busy.value !== null) return
  busy.value = user.id
  try {
    const resp = await changeManagedUserStatus(user.id, disabling ? 1 : 0)
    if (toast.result(resp, `Đã ${action} người dùng`)) await load()
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    busy.value = null
  }
}
onMounted(load)
onBeforeUnmount(() => { sequence++ })

// 编辑昵称、邮箱与角色: 角色不能修改当前登录账号, 也不能降级最后一个可用管理员(服务端校验)
const edit = reactive({ open: false, loading: false, id: 0, userName: '', nickName: '', email: '', role: 'member' })
const editingSelf = computed(() => edit.id === authState.user?.id)
const editRoleOptions = computed<UiOption[]>(() => [
  { label: 'Quản trị viên', value: 'admin', disabled: editingSelf.value, hint: editingSelf.value ? 'Không thể sửa vai trò của tài khoản đang đăng nhập' : '' },
  { label: 'Người dùng thường', value: 'member', disabled: editingSelf.value, hint: editingSelf.value ? 'Không thể sửa vai trò của tài khoản đang đăng nhập' : '' },
])
const openEdit = (user: ManagedUser) => {
  if (busy.value !== null) return
  Object.assign(edit, {
    open: true, loading: false, id: user.id, userName: user.userName,
    nickName: user.nickName || '', email: user.email || '', role: user.role,
  })
}
const saveEdit = async () => {
  if (edit.loading) return
  edit.loading = true
  try {
    const resp = await updateManagedUser({
      id: edit.id, nickName: edit.nickName.trim(), email: edit.email.trim(), role: edit.role,
    })
    if (toast.result(resp, 'Đã cập nhật thông tin người dùng')) {
      edit.open = false
      await load()
    }
  } catch {
    // 请求层已统一显示网络和鉴权错误。
  } finally {
    edit.loading = false
  }
}
</script>
