<template>
  <div class="page">
    <UiPageHead eyebrow="Trang web" title="Cấu hình trang" desc="Tên trang web, thông tin SEO, thông báo trang chủ và công tắc bảo trì"/>

    <form class="panel cfg" @submit.prevent="updateBasicConfig">
      <UiField label="Tên trang web">
        <UiInput v-model="site.siteName" placeholder="Hiển thị trên thanh điều hướng, chân trang và tiêu đề trình duyệt"/>
      </UiField>
      <UiField label="Tên miền trang web" hint="Địa chỉ đầy đủ, ví dụ: https://film.example.com hoặc http://127.0.0.1:3600">
        <UiInput v-model="site.domain"/>
      </UiField>
      <UiField label="Logo trang web">
        <div class="logo-row">
          <img v-if="site.logo" class="admin-thumb logo-preview" :src="site.logo" alt="" @click="Preview([site.logo])"/>
          <div class="admin-inline">
            <UiInput v-model="site.logo" placeholder="URL hình ảnh Logo" clearable/>
            <UiUpload :loading="uploading" @file="onUpload"/>
          </div>
        </div>
      </UiField>
      <UiField label="Từ khoá tìm kiếm" hint="Từ khoá SEO, nhiều từ cách nhau bằng dấu phẩy">
        <UiInput v-model="site.keyword"/>
      </UiField>
      <UiField label="Mô tả trang web">
        <UiInput v-model="site.describe" type="textarea" :rows="2"/>
      </UiField>
      <UiField label="Địa chỉ trình phát" hint="Chỉ dùng cho các luồng không phải jlplayer. Có thể điền tên miền, địa chỉ kết thúc bằng ?url= hoặc mẫu chứa {url}. Để trống sẽ dùng https://jimaoys99.com/parse?url=">
        <UiInput v-model="site.playerUrl" placeholder="Ví dụ: https://example.com/parse?url={url}&autoplay=1" clearable/>
      </UiField>
      <UiField label="Khoá trang xác minh người dùng" hint="Site Key của Cloudflare Turnstile, sau khi điền trang đăng ký phía người dùng sẽ hiển thị xác minh người dùng; để trống cả khoá này và khoá riêng bên dưới để tắt">
        <UiInput v-model="site.turnstileSiteKey" placeholder="Ví dụ: 0x4AAAAAAA..." clearable/>
      </UiField>
      <UiField label="Khoá riêng xác minh người dùng" hint="Secret Key của Cloudflare Turnstile, chỉ lưu ở phía máy chủ, không gửi xuống trang người dùng">
        <UiInput v-model="site.turnstileSecretKey" type="password" placeholder="Ví dụ: 0x4AAAAAAA..." clearable/>
      </UiField>
      <UiField label="Thông báo trang chủ" hint="Thông báo chạy bên dưới Hero trang chủ, để trống sẽ hiển thị lời chào mặc định">
        <UiInput v-model="site.notice" type="textarea" :rows="2" placeholder="Nhiều đoạn nội dung có thể cách nhau bằng dấu ·"/>
      </UiField>
      <UiField label="Trạng thái trang web">
        <UiSwitch v-model="site.state" active-text="Bật" inactive-text="Tắt"/>
      </UiField>
      <UiField label="Thông báo bảo trì" hint="Văn bản hiển thị cho khách khi trang web đóng">
        <UiInput v-model="site.hint" :disabled="site.state"/>
      </UiField>

      <div class="cfg__foot">
        <UiButton variant="danger" @click="resetToDefault">Khôi phục cấu hình mặc định</UiButton>
        <span class="grow"/>
        <UiButton @click="getBasicInfo">Huỷ thay đổi</UiButton>
        <UiButton variant="primary" native-type="submit" :loading="saving">Lưu</UiButton>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ApiGet, ApiPost } from '@/utils/request'
import { toast } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { uploadImage } from '@/utils/upload'
import { Preview } from '@/utils/preview'
import { refreshSiteConfig } from '@/utils/siteConfig'
import { UiButton, UiField, UiInput, UiPageHead, UiSwitch, UiUpload } from '@/components/ui'

const blank = () => ({ siteName: '', domain: '', logo: '', keyword: '', describe: '', notice: '', state: true, hint: '', playerUrl: '', turnstileSiteKey: '', turnstileSecretKey: '' })
const site = ref(blank())
const saving = ref(false)
const uploading = ref(false)

const getBasicInfo = () => {
  ApiGet('/manage/config/basic').then((resp: any) => {
    if (resp.code === 0) site.value = { ...blank(), ...resp.data }
    else toast.error(resp.msg)
  })
}

const updateBasicConfig = () => {
  if (!site.value.siteName.trim()) return toast.error('Tên trang web không được để trống')
  saving.value = true
  ApiPost('/manage/config/basic/update', site.value).then((resp: any) => {
    if (toast.result(resp)) {
      // 前台缓存的站点配置立即失效, 播放页下次打开使用新地址
      refreshSiteConfig()
      getBasicInfo()
    }
  }).finally(() => (saving.value = false))
}

const resetToDefault = async () => {
  if (!(await confirm({ title: 'Khôi phục cấu hình mặc định', message: 'Cấu hình trang sẽ khôi phục về giá trị ban đầu, các thay đổi hiện tại sẽ mất, có tiếp tục không?', danger: true, confirmText: 'Khôi phục' }))) return
  ApiGet('/manage/config/basic/reset').then((resp: any) => {
    if (toast.result(resp)) getBasicInfo()
  })
}

const onUpload = async (file: File) => {
  uploading.value = true
  const url = await uploadImage(file)
  uploading.value = false
  if (url) site.value.logo = url
}

onMounted(getBasicInfo)
</script>

<style scoped>
.cfg {
  max-width: 860px;
  padding: 1.5rem;
  --field-label-w: 96px;
}

.logo-row {
  display: flex;
  align-items: center;
  gap: .75rem;
  width: 100%;
}

.logo-preview {
  flex: 0 0 auto;
  width: 36px;
  height: 36px;
  border-radius: 9px;
}

.cfg__foot {
  display: flex;
  flex-wrap: wrap;
  gap: .5rem;
  margin-top: 1.5rem;
  padding-top: 1.25rem;
  border-top: 1px solid var(--line);
}

.grow {
  flex: 1 1 auto;
}
</style>
