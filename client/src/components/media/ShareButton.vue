<template>
  <button class="chip" type="button" @click="share">Chia sẻ</button>
  <UiDialog v-model="showFallback" title="Chia sẻ liên kết" width="520px">
    <p class="share__hint">Không thể chia sẻ tự động, vui lòng sao chép liên kết bên dưới.</p>
    <input ref="urlInput" class="share__url" :value="url" readonly @focus="selectUrl" @click="selectUrl"/>
    <template #footer>
      <button class="btn btn-ghost" type="button" @click="selectUrl">Chọn liên kết</button>
      <button class="btn btn-primary" type="button" @click="copy">Sao chép liên kết</button>
    </template>
  </UiDialog>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import UiDialog from '@/components/ui/UiDialog.vue'
import { toast } from '@/utils/toast'
const props = defineProps<{ url: string; title?: string }>()
const showFallback = ref(false)
const urlInput = ref<HTMLInputElement>()
const selectUrl = () => { urlInput.value?.focus(); urlInput.value?.select() }
const copy = async () => {
  try { await navigator.clipboard.writeText(props.url); toast.success('Đã sao chép liên kết'); showFallback.value = false }
  catch { selectUrl(); toast.info('Vui lòng sao chép thủ công liên kết đã chọn') }
}
const share = async () => {
  if (navigator.share) {
    try { await navigator.share({ title: props.title || 'Chia sẻ phim', url: props.url }); return }
    catch (error) { if ((error as DOMException)?.name === 'AbortError') return }
  }
  try { await navigator.clipboard.writeText(props.url); toast.success('Đã sao chép liên kết') }
  catch { showFallback.value = true }
}
</script>
<style scoped>
.share__hint { margin: 0 0 .8rem; color: var(--fg-muted); font-size: 13px; }
.share__url { width: 100%; height: 42px; padding: 0 .8rem; border: 1px solid var(--line); border-radius: var(--r-sm); color: var(--fg); background: var(--surface); }
</style>
