<template>
  <div class="vjs-wrap">
    <media-i18n lang="vi">
      <video-player :key="playerKey">
        <video-skin>
          <hlsjs-video
            v-if="kind === 'hls'"
            ref="mediaRef"
            :src="src"
            :poster="poster || undefined"
            playsinline
            @loadedmetadata="onLoadedMetadata"
            @timeupdate="onTimeUpdate"
            @error="onError"
          />
          <video
            v-else
            ref="mediaRef"
            :src="src"
            :poster="poster || undefined"
            playsinline
            @loadedmetadata="onLoadedMetadata"
            @timeupdate="onTimeUpdate"
            @error="onError"
          />
        </video-skin>
      </video-player>
    </media-i18n>

    <div v-if="errorMessage" class="vjs-error" role="alert">
      <p>{{ errorMessage }}</p>
      <p class="vjs-error__hint">Bạn có thể thử tải lại hoặc chuyển sang luồng phát khác bên cạnh.</p>
      <button class="chip" type="button" @click="retry">Thử lại</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@videojs/html/i18n/locales/vi/register'
import '@videojs/html/i18n'
import '@videojs/html/video/player'
import '@videojs/html/video/skin'
import '@videojs/html/media/hlsjs-video'

import { computed, onBeforeUnmount, ref, watch } from 'vue'

const props = defineProps<{
  src: string
  kind: 'hls' | 'native'
  resumeSeconds?: number
  poster?: string
}>()

const emit = defineEmits<{
  progress: [value: { progress: number; duration: number }]
  error: [message: string]
}>()

const mediaRef = ref<(HTMLMediaElement & { currentTime: number; duration: number; pause: () => void }) | null>(null)
const errorMessage = ref('')
const retryCount = ref(0)
let hasResumed = false

const playerKey = computed(() => `${props.kind}:${props.src}:${retryCount.value}`)

watch(
  () => [props.src, props.kind],
  () => {
    errorMessage.value = ''
    hasResumed = false
  },
)

const onLoadedMetadata = () => {
  errorMessage.value = ''
  const media = mediaRef.value
  const target = Number(props.resumeSeconds || 0)
  if (!media || hasResumed) return
  if (Number.isFinite(target) && target >= 5 && Number.isFinite(media.duration) && target < media.duration - 5) {
    try {
      media.currentTime = target
    } catch { /* ignore seek before buffer ready */ }
  }
  hasResumed = true
}

const onTimeUpdate = () => {
  const media = mediaRef.value
  if (!media) return
  const current = Number(media.currentTime)
  const duration = Number(media.duration)
  if (!Number.isFinite(current) || current < 0) return
  emit('progress', {
    progress: current,
    duration: Number.isFinite(duration) && duration >= current ? duration : 0,
  })
}

const onError = () => {
  const message = 'Không thể phát video từ nguồn này (có thể do lỗi mạng, định dạng hoặc CORS).'
  errorMessage.value = message
  emit('error', message)
}

const retry = () => {
  errorMessage.value = ''
  hasResumed = false
  retryCount.value += 1
}

onBeforeUnmount(() => {
  try {
    mediaRef.value?.pause?.()
  } catch { /* ignore unmount pause errors */ }
})
</script>

<style scoped>
.vjs-wrap { position: relative; width: 100%; height: 100%; background: #000; }
.vjs-wrap media-i18n,
.vjs-wrap video-player,
.vjs-wrap video-skin { display: block; width: 100%; height: 100%; }
.vjs-wrap video-skin { aspect-ratio: 16 / 9; }
.vjs-wrap hlsjs-video,
.vjs-wrap video { width: 100%; height: 100%; }
.vjs-error {
  position: absolute; inset: 0; z-index: 20;
  display: flex; flex-direction: column; align-items: center; justify-content: center;
  gap: 10px; padding: 20px; text-align: center;
  background: rgba(18, 17, 16, 0.92); color: #f4f2ee;
}
.vjs-error__hint { font-size: 13px; color: var(--fg-subtle, #a8a29e); max-width: 420px; }
</style>
