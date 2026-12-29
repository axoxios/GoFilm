<template>
  <section class="media">
    <header class="media__head">
      <div>
        <h2 class="media__title">{{ isHistory ? 'Lịch sử xem' : 'Yêu thích của tôi' }}</h2>
        <p class="media__desc">{{ isHistory ? 'Tiếp tục xem từ tiến trình lần trước.' : 'Tất cả phim yêu thích của bạn đều ở đây.' }}</p>
      </div>
      <button v-if="isHistory && items.length" class="btn btn-ghost btn-sm" type="button" @click="clearAll">Xoá toàn bộ lịch sử</button>
    </header>

    <div v-if="loading" class="media__state">Đang tải…</div>
    <div v-else-if="failed" class="media__state">Tải thất bại <button class="text-button" type="button" @click="load(1)">Thử lại</button></div>
    <EmptyState v-else-if="!items.length" :text="isHistory ? 'Chưa có lịch sử xem' : 'Chưa có phim yêu thích nào'">
      <RouterLink class="btn btn-primary btn-sm" to="/">Khám phá phim</RouterLink>
    </EmptyState>
    <div v-else class="media__grid">
      <article v-for="entry in items" :key="String(entry.mid)" class="media-card">
        <RouterLink class="media-card__poster" :to="detailLocation(entry)">
          <img v-if="movie(entry)?.picture" :src="movie(entry).picture" :alt="movie(entry)?.name || 'Áp phích phim'" loading="lazy" @error="hideImage"/>
          <span v-else class="media-card__fallback">{{ (movie(entry)?.name || 'P').slice(0, 1) }}</span>
          <span v-if="isHistory && entry.duration > 0" class="media-card__progress"><i :style="{ width: `${progress(entry)}%` }"/></span>
        </RouterLink>
        <div class="media-card__info">
          <RouterLink class="media-card__title line-1" :to="detailLocation(entry)">{{ movie(entry)?.name || `Phim ${entry.mid}` }}</RouterLink>
          <p v-if="isHistory" class="media-card__meta">{{ entry.episode || 'Xem tiếp' }}<span v-if="entry.duration"> · {{ mediaTime(entry.progress) }} / {{ mediaTime(entry.duration) }}</span></p>
          <p v-else class="media-card__meta">Đã yêu thích lúc {{ mediaDate(entry.createdAt) }}</p>
          <div class="media-card__actions">
            <RouterLink v-if="isHistory" class="btn btn-primary btn-sm" :to="playLocation(entry)">Tiếp tục phát</RouterLink>
            <button v-else class="btn btn-ghost btn-sm" type="button" :disabled="busy === String(entry.mid)" @click="removeFavorite(entry)">{{ busy === String(entry.mid) ? 'Đang xử lý…' : 'Bỏ yêu thích' }}</button>
            <button v-if="isHistory" class="text-button" type="button" @click="removeHistory(entry)">Xoá</button>
          </div>
        </div>
      </article>
    </div>
    <Pagination v-if="paging.pageCount > 1" :current="paging.current" :page-count="paging.pageCount" @change="load"/>
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import { confirm } from '@/utils/confirm'
import { toast } from '@/utils/toast'
import { mediaApi, mediaDate, mediaTime, type FavoriteEntry, type HistoryEntry, type Paging } from '@/utils/userMedia'
const route = useRoute()
const isHistory = computed(() => route.path === '/me/history')
const items = ref<any[]>([])
const paging = ref<Paging>({ current: 1, pageSize: 12, total: 0, pageCount: 1 })
const loading = ref(false); const failed = ref(false); const busy = ref('')
const movie = (entry: any): Record<string, any> => entry?.movie || {}
const progress = (entry: HistoryEntry) => entry.duration ? Math.min(100, Math.round(entry.progress / entry.duration * 100)) : 0
const detailLocation = (entry: HistoryEntry | FavoriteEntry) => ({ path: '/vod/detail', query: { id: String(entry.mid) } })
const playLocation = (entry: HistoryEntry) => ({ path: '/vod/play', query: { id: String(entry.mid), sid: String(entry.sourceId), ep: String(entry.episodeIndex), resume: '1' } })
const hideImage = (event: Event) => ((event.target as HTMLImageElement).style.visibility = 'hidden')
let loadSeq = 0
const load = async (page = 1) => {
  const seq = ++loadSeq
  loading.value = true; failed.value = false
  try {
    const result = isHistory.value ? await mediaApi.history(page) : await mediaApi.favorites(page)
    if (seq !== loadSeq) return
    if (!result.list?.length && page > 1) { await load(page - 1); return }
    items.value = result.list || []; paging.value = result.paging || paging.value
  } catch { if (seq === loadSeq) failed.value = true }
  finally { if (seq === loadSeq) loading.value = false }
}
const removeHistory = async (entry: HistoryEntry) => {
  if (!await confirm({ title: 'Xoá bản ghi', message: 'Bạn có chắc muốn xoá bản ghi xem này không?', danger: true })) return
  try { await mediaApi.deleteHistory(entry.mid); toast.success('Đã xoá bản ghi'); await load(paging.value.current) } catch { /* API layer reports failure */ }
}
const clearAll = async () => {
  if (!await confirm({ title: 'Xoá toàn bộ lịch sử', message: 'Bạn có chắc muốn xoá toàn bộ lịch sử xem không? Thao tác này không thể hoàn tác.', danger: true })) return
  try { await mediaApi.clearHistory(); toast.success('Đã xoá toàn bộ lịch sử xem'); await load(1) } catch { /* API layer reports failure */ }
}
const removeFavorite = async (entry: FavoriteEntry) => {
  busy.value = String(entry.mid)
  try { await mediaApi.favorite(entry.mid, false); toast.success('Đã bỏ yêu thích'); await load(paging.value.current) } catch { /* API layer reports failure */ } finally { busy.value = '' }
}
onMounted(() => load())
watch(isHistory, () => load(1))
</script>
<style scoped>
.media__head { display:flex; align-items:flex-start; justify-content:space-between; gap:1rem; margin-bottom:1.1rem; }
.media__title { font-family:var(--font-display); font-size:19px; font-weight:600; }
.media__desc { margin-top:.2rem; color:var(--fg-subtle); font-size:12.5px; }
.media__state { padding:4rem 0; text-align:center; color:var(--fg-subtle); }
.media__grid { display:grid; grid-template-columns:repeat(auto-fill,minmax(160px,1fr)); gap:1.35rem 1rem; }
.media-card { min-width:0; overflow:hidden; border:1px solid var(--line); border-radius:var(--r-md); background:var(--bg-elevated); }
.media-card__poster { position:relative; display:block; aspect-ratio:2/3; overflow:hidden; background:var(--surface-2); }
.media-card__poster img { width:100%; height:100%; object-fit:cover; transition:transform .3s var(--ease); }
.media-card__poster:hover img { transform:scale(1.04); }
.media-card__fallback { display:grid; place-items:center; height:100%; font:2.8rem var(--font-display); color:var(--fg-faint); }
.media-card__progress { position:absolute; right:0; bottom:0; left:0; height:4px; background:rgb(0 0 0 / .35); }
.media-card__progress i { display:block; height:100%; background:var(--accent); }
.media-card__info { padding:.7rem; }
.media-card__title { display:block; color:var(--fg); font-size:13.5px; font-weight:600; }
.media-card__meta { margin:.3rem 0 0; color:var(--fg-subtle); font-size:12px; }
.media-card__actions { display:flex; align-items:center; justify-content:space-between; gap:.45rem; margin-top:.7rem; }
.media-card__actions .btn { height:30px; padding:0 .7rem; font-size:12.5px; }
.text-button { color:var(--accent); font-size:12px; }
@media (max-width:600px) { .media__grid { gap:1rem .75rem; } .media-card__info { padding:.6rem; } }
</style>
