<template>
  <div class="page">
    <UiPageHead :title="isEdit ? 'Chỉnh sửa phim' : 'Thêm phim'" :desc="isEdit ? `ID phim: ${targetMid} · Không thể sửa ID` : 'Nhập phim thủ công, ID phim do máy chủ tự động tạo'">
      <RouterLink to="/admin/film" class="ui-btn">Quay lại danh sách phim</RouterLink>
    </UiPageHead>
    <p v-if="loading" class="subtle" role="status">Đang đọc thông tin gốc của phim…</p>
    <p v-else-if="loadError" role="alert">{{ loadError }} <UiButton size="sm" @click="loadFilm">Tải lại</UiButton></p>
    <form v-else class="panel add-form" @submit.prevent="submitFilm">
      <p v-if="isEdit" class="edit-notice">Chỉnh sửa thủ công có thể bị lần thu thập sau ghi đè. Nguồn thu thập chỉ được bổ sung sau khi xác nhận, không tự động suy đoán nguồn của phim cũ.</p>
      <fieldset class="add-fields" :disabled="saving || uploading">
      <section class="add-section">
        <h2 class="add-section__title">Thông tin cơ bản</h2>
        <div class="admin-form">
          <UiField label="Danh mục phim">
            <UiSelect v-model="currentClass" :options="categories" label-key="label" value-key="id" filterable
                      :empty-value="'0'" placeholder="Chọn danh mục phim" @change="changeClass"/>
          </UiField>
          <UiField v-if="isEdit" label="Trang nguồn thu thập" hint="Giữ nguyên không rõ hoặc xác nhận bổ sung; không đoán theo tên nguồn phát">
            <UiSelect v-model="form.sourceId" :options="sourceOptions" label-key="name" value-key="id" :empty-value="''"/>
          </UiField>
          <UiField label="Tên phim">
            <UiInput v-model="form.name" placeholder="Bắt buộc" clearable/>
          </UiField>
          <UiField label="Tên gọi khác của phim">
            <UiInput v-model="form.subTitle" placeholder="Có thể để trống" clearable/>
          </UiField>
          <UiField label="Tên phim tiếng Anh">
            <UiInput v-model="form.enName" placeholder="Có thể để trống" clearable/>
          </UiField>
          <UiField label="Chữ cái đầu">
            <UiInput v-model="form.initial" placeholder="Chữ cái đầu để tra cứu, viết hoa" clearable/>
          </UiField>
          <UiField label="Nhãn nội dung" class="is-full">
            <UiInput v-model="form.classTag" placeholder="Nhiều nhãn cách nhau bằng dấu phẩy: kỳ ảo, học đường, tình cảm" clearable/>
          </UiField>
          <UiField label="Trạng thái cập nhật">
            <UiInput v-model="form.remarks" placeholder="Hoàn thành / HD / Cập nhật đến tập xx" clearable/>
          </UiField>
          <UiField label="Trạng thái phim">
            <UiInput v-model="form.state" placeholder="Phim chính / Trailer" clearable/>
          </UiField>
        </div>
      </section>

      <section class="add-section">
        <h2 class="add-section__title">Diễn viên, đoàn làm phim và phát hành</h2>
        <div class="admin-form">
          <UiField label="Đạo diễn">
            <UiInput v-model="form.director" placeholder="Nhiều tên cách nhau bằng dấu phẩy" clearable/>
          </UiField>
          <UiField label="Diễn viên chính">
            <UiInput v-model="form.actor" placeholder="Nhiều tên cách nhau bằng dấu phẩy" clearable/>
          </UiField>
          <UiField label="Biên kịch">
            <UiInput v-model="form.writer" placeholder="Nhiều tên cách nhau bằng dấu phẩy" clearable/>
          </UiField>
          <UiField label="Thời gian phát hành">
            <UiInput v-model="form.releaseDate" placeholder="YYYY-MM-DD" clearable/>
          </UiField>
          <UiField label="Khu vực">
            <UiInput v-model="form.area" placeholder="Ví dụ: Đại lục" clearable/>
          </UiField>
          <UiField label="Ngôn ngữ">
            <UiInput v-model="form.language" placeholder="Ví dụ: Tiếng phổ thông" clearable/>
          </UiField>
          <UiField label="Năm">
            <UiInput v-model="form.year" placeholder="YYYY" clearable/>
          </UiField>
          <UiField label="ID Douban">
            <UiInput v-model="form.dbId" placeholder="Có thể để trống" clearable/>
          </UiField>
          <UiField label="Điểm Douban">
            <UiInput v-model="form.dbScore" placeholder="Ví dụ: 8.6" clearable/>
          </UiField>
          <UiField label="Độ phổ biến của phim">
            <UiInput v-model="form.hits" placeholder="Số lượt xem, mặc định 0" clearable/>
          </UiField>
          <UiField v-if="isEdit" label="Thời gian cập nhật">
            <UiInput v-model="form.updateTime" placeholder="YYYY-MM-DD HH:mm:ss"/>
          </UiField>
          <UiField v-if="isEdit" label="Dấu thời gian thêm">
            <UiInput v-model="form.addTime" placeholder="Dấu thời gian Unix (giây)"/>
          </UiField>
        </div>
      </section>

      <section class="add-section">
        <h2 class="add-section__title">Áp phích và phát</h2>
        <div class="admin-form">
          <UiField label="Áp phích phim" class="is-full">
            <div class="poster-row">
              <img v-if="form.picture" class="admin-thumb poster-preview" :src="form.picture" alt=""
                   @click="Preview([form.picture])"/>
              <div class="admin-inline">
                <UiInput v-model="form.picture" placeholder="URL hình ảnh, hoặc nhấn nút bên phải để tải lên" clearable/>
                <UiUpload :loading="uploading" @file="onUpload"/>
              </div>
            </div>
          </UiField>
          <UiField v-if="!isEdit" label="Nguồn phát" class="is-full">
            <UiInput v-model="playFrom" placeholder="Tên nguồn phát, ví dụ: xxm3u8" clearable/>
          </UiField>
          <UiField label="Tóm tắt nội dung" class="is-full">
            <UiInput v-model="form.content" type="textarea" :rows="3" placeholder="Mô tả nội dung phim"/>
          </UiField>
          <UiField v-if="isEdit" label="Giới thiệu ngắn" class="is-full">
            <UiInput v-model="form.blurb" type="textarea" :rows="2"/>
          </UiField>
          <UiField v-if="isEdit" label="Địa chỉ phát" class="is-full" :hint="`Số tập tối đa trong một nhóm phát: ${maxEpisodes}; tên và địa chỉ của mỗi nhóm được lưu độc lập, không gộp hay loại bỏ luồng phát`">
            <PlaybackGroups v-model="form.playList" v-model:names="form.playFrom"/>
          </UiField>
          <UiField v-if="isEdit" label="Nguồn tải xuống" class="is-full">
            <UiInput v-model="form.DownFrom" clearable/>
          </UiField>
          <UiField v-if="isEdit" label="Địa chỉ tải xuống" class="is-full">
            <PlaybackGroups v-model="form.downloadList" download/>
          </UiField>
          <UiField v-if="!isEdit" label="Địa chỉ phát" class="is-full" hint="Mỗi tập theo định dạng Tên$Địa chỉ, nhiều tập cách nhau bằng dấu #">
            <UiInput v-model="form.playLink" type="textarea" :rows="4"
                     placeholder="Tập 01$https://xxx/index.m3u8#Tập 02$https://xxx/index.m3u8"/>
          </UiField>
        </div>
      </section>

      </fieldset>
      <div class="add-foot">
        <UiButton :disabled="saving" @click="isEdit ? reloadFilm() : resetForm()">{{ isEdit ? 'Tải lại' : 'Xoá thông tin' }}</UiButton>
        <UiButton variant="primary" native-type="submit" :loading="saving">{{ isEdit ? 'Lưu thay đổi' : 'Thêm phim' }}</UiButton>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute } from 'vue-router'
import PlaybackGroups, { type PlayItem } from './PlaybackGroups.vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { uploadImage } from '@/utils/upload'
import { Preview } from '@/utils/preview'
import { UiButton, UiField, UiInput, UiPageHead, UiSelect, UiUpload } from '@/components/ui'

// 字段名与后端 FilmDetailVo 的 json tag 保持一致
const blankForm = () => ({
  id: '', mid: '', sourceId: '', revision: 0,
  cid: '0',
  pid: '0',
  cName: '',
  name: '',
  picture: '',
  subTitle: '',
  enName: '',
  initial: '',
  classTag: '',
  actor: '',
  director: '',
  writer: '',
  content: '',
  remarks: '',
  releaseDate: '',
  area: '',
  language: '',
  year: '',
  state: '',
  dbId: '',
  dbScore: '',
  hits: '',
  blurb: '', updateTime: '', addTime: '', DownFrom: '',
  playFrom: [] as string[], playList: [] as PlayItem[][], downloadList: [] as PlayItem[][],
  playLink: '',
})

const form = ref(blankForm())
const playFrom = ref('')
const currentClass = ref('0')
const categories = ref<any[]>([])
const saving = ref(false)
const uploading = ref(false)
const route = useRoute()
const targetMid = computed(() => String(route.params.mid || ''))
const isEdit = computed(() => !!targetMid.value)
const loading = ref(false)
const loadError = ref('')
const sources = ref<{ id: string, name: string }[]>([])
const sourceOptions = computed(() => {
  const list = [{ id: '', name: 'Nguồn không rõ / Thêm thủ công' }, ...sources.value]
  if (form.value.sourceId && !list.some((s) => s.id === form.value.sourceId)) {
    list.push({ id: form.value.sourceId, name: `Trang nguồn đã bị xoá (${form.value.sourceId})` })
  }
  return list
})
const maxEpisodes = computed(() => form.value.playList.reduce((max, g) => Math.max(max, g.length), 0))
let original = ''
const currentState = () => JSON.stringify({ form: form.value, playFrom: playFrom.value })
const dirty = computed(() => !!original && currentState() !== original)
let loadSequence = 0

const changeClass = (id: any) => {
  const c = categories.value.find((item) => String(item.id) === String(id))
  form.value.cid = String(c?.id ?? '0')
  form.value.pid = String(c?.pid ?? '0')
  form.value.cName = c?.name ?? ''
}

const onUpload = async (file: File) => {
  uploading.value = true
  const url = await uploadImage(file)
  uploading.value = false
  if (url) form.value.picture = url
}

const toInt = (v: number | string) => {
  const n = Number(v)
  return Number.isFinite(n) ? Math.trunc(n) : 0
}

const addFilm = () => {
  const f = form.value
  if (!f.cid || f.cid === '0') return toast.error('Vui lòng chọn danh mục phim')
  if (!f.name.trim()) return toast.error('Tên phim không được để trống')
  if (!f.playLink.trim()) return toast.error('Địa chỉ phát không được để trống')
  saving.value = true
  ApiPost('/manage/film/add', {
    ...f,
    id: undefined,
    cid: toInt(f.cid), pid: toInt(f.pid),
    dbId: toInt(f.dbId),
    hits: toInt(f.hits),
    playFrom: playFrom.value.trim() ? [playFrom.value.trim()] : [],
  }).then((resp: any) => {
    if (toast.result(resp)) {
      form.value = blankForm()
      playFrom.value = ''
      currentClass.value = '0'
      original = currentState()
    }
  }).finally(() => (saving.value = false))
}

const resetForm = async () => {
  if (!(await confirm({ title: 'Xoá thông tin', message: 'Xác nhận xoá thông tin phim đã điền?' }))) return
  form.value = blankForm()
  playFrom.value = ''
  currentClass.value = '0'
  original = currentState()
}

const setCategories = (tree: any) => {
  const list: any[] = []
  const visit = (nodes: any[], path: string[] = []) => {
    for (const c of nodes || []) {
      const names = [...path, c.name]
      if (c.children?.length) visit(c.children, names)
      else list.push({ ...c, id: String(c.id), pid: String(c.pid ?? '0'), label: names.join(' / ') })
    }
  }
  visit(tree?.children || [])
  categories.value = list
}
const loadFilm = async () => {
  const seq = ++loadSequence
  const mid = targetMid.value
  loading.value = true
  loadError.value = ''
  try {
    if (mid) {
      const resp: any = await ApiGet('/manage/film/detail', { id: mid })
      if (seq !== loadSequence) return
      if (resp.code !== 0) { loadError.value = resp.msg || 'Đọc thông tin phim thất bại'; return }
      const film = resp.data.film
      form.value = { ...blankForm(), ...film, playList: film.playList || [], playFrom: film.playFrom || [], downloadList: film.downloadList || [] }
      for (const key of ['id', 'mid', 'cid', 'pid', 'dbId', 'hits', 'addTime'] as const) form.value[key] = String(film[key] ?? '0')
      sources.value = resp.data.sources || []
      setCategories(resp.data.categories)
      currentClass.value = form.value.cid
    } else {
      form.value = blankForm()
      playFrom.value = ''
      currentClass.value = '0'
      const resp: any = await ApiGet('/manage/film/class/tree')
      if (seq !== loadSequence) return
      if (resp.code !== 0) { loadError.value = resp.msg || 'Đọc danh mục thất bại'; return }
      setCategories(resp.data)
    }
    original = currentState()
  } catch {
    if (seq === loadSequence) loadError.value = 'Không thể đọc thông tin, vui lòng thử lại sau'
  } finally {
    if (seq === loadSequence) loading.value = false
  }
}
const reloadFilm = async () => {
  if (dirty.value && !(await confirm({ title: 'Tải lại', message: 'Tải lại sẽ bỏ các thay đổi chưa lưu, có tiếp tục không?' }))) return
  await loadFilm()
}
const saveEdit = async () => {
  const f = form.value
  if (!f.name.trim()) return toast.error('Tên phim không được để trống')
  if (!f.cid || f.cid === '0') return toast.error('Vui lòng chọn danh mục phim')
  for (const key of ['dbId', 'hits', 'addTime'] as const) {
    if (f[key] !== '' && !/^\d+$/.test(f[key])) return toast.error('ID Douban, độ phổ biến và dấu thời gian thêm phải là số nguyên không âm')
  }
  for (const group of [...f.playList, ...f.downloadList]) {
    for (const item of group) {
      try {
        const u = new URL(item.link)
        if (!['http:', 'https:'].includes(u.protocol)) throw new Error()
      } catch { return toast.error(`“${item.episode || 'Tập chưa đặt tên'}” địa chỉ phải là URL HTTP(S) đầy đủ`) }
    }
  }
  saving.value = true
  try {
    const resp: any = await ApiPost('/manage/film/update', { ...f, dbId: f.dbId || '0', hits: f.hits || '0', addTime: f.addTime || '0' })
    if (toast.result(resp)) await loadFilm()
  } catch {
    // 网络层统一展示错误；发生冲突时保留表单，由用户决定是否重新加载。
  } finally { saving.value = false }
}
const submitFilm = () => isEdit.value ? saveEdit() : addFilm()
const canLeave = async () => {
  if (saving.value || uploading.value) return false
  if (!dirty.value) return true
  return await confirm({ title: 'Bỏ thay đổi', message: 'Có thông tin phim chưa lưu, xác nhận rời khỏi?' })
}
onBeforeRouteLeave(canLeave)
onBeforeRouteUpdate(canLeave)
watch(targetMid, loadFilm, { immediate: true })
</script>

<style scoped>
.add-fields { border: 0; padding: 0; margin: 0; min-width: 0; }
.edit-notice { margin: 0 0 1.25rem; font-size: 13px; line-height: 1.6; color: var(--fg-muted); }
.add-form {
  padding: 1.5rem;
  --field-label-w: 76px;
}

.add-section + .add-section {
  margin-top: 1.75rem;
  padding-top: 1.5rem;
  border-top: 1px solid var(--line);
}

.add-section__title {
  margin-bottom: 1rem;
  font-family: var(--font-display);
  font-size: 16px;
  font-weight: 600;
}

.poster-row {
  display: flex;
  align-items: flex-start;
  gap: .75rem;
  width: 100%;
}

.poster-preview {
  flex: 0 0 auto;
  width: 54px;
  height: 72px;
}

.add-foot {
  display: flex;
  justify-content: flex-end;
  gap: .5rem;
  margin-top: 1.75rem;
}
</style>
