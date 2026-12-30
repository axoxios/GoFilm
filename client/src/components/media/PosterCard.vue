<template>
  <RouterLink class="poster-card" :to="{ path: '/vod/detail', query: { id: String(item.id) } }">
    <div class="poster-card__media">
      <span v-if="imageStatus !== 'loaded'" class="poster-card__fallback" aria-hidden="true">
        {{ (item.name || 'Không rõ').slice(0, 1) }}
      </span>
      <img
          v-if="item.picture && imageStatus !== 'failed'"
          :key="item.picture"
          class="poster-card__img"
          :class="{ 'is-loaded': imageStatus === 'loaded' }"
          :src="item.picture"
          alt=""
          loading="lazy"
          @load="imageStatus = 'loaded'"
          @error="imageStatus = 'failed'"
      />

      <span v-if="score > 0" class="badge badge--score">
        <svg viewBox="0 0 24 24" width="11" height="11" aria-hidden="true">
          <path fill="currentColor"
                d="M12 2.5l2.9 5.9 6.6.9-4.8 4.6 1.2 6.5-5.9-3.1-5.9 3.1 1.2-6.5L2.5 9.3l6.6-.9z"/>
        </svg>
        {{ score.toFixed(1) }}
      </span>

      <span v-if="remarkText" class="badge badge--state">{{ remarkText }}</span>
    </div>

    <h3 class="poster-card__title line-1">{{ item.name }}</h3>
    <p class="poster-card__meta line-1">{{ metaText }}</p>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = defineProps<{
  item: Record<string, any>
  width?: string
  showClass?: boolean
}>()

const imageStatus = ref<'pending' | 'loaded' | 'failed'>('pending')
watch(() => props.item.picture, () => { imageStatus.value = 'pending' })

const score = computed(() => {
  const s = Number(props.item?.score ?? 0)
  return Number.isFinite(s) ? s : 0
})

const remarkText = computed(() => {
  const raw = props.item?.remarks
  if (typeof raw !== 'string' && !(typeof raw === 'number' && Number.isFinite(raw) && raw !== 0)) {
    return ''
  }

  const r = String(raw).normalize('NFC').replace(/\s+/g, ' ').trim()
  if (!r) return ''

  const chars = Array.from(r)
  if (chars.length <= 10) return r

  const SEP = '[\\s,;|/\\\\()\\[\\]{}:.\\-–—·•+_~【】]'
  const B = `(?:^|${SEP})`
  const E = `(?=$|${SEP})`
  const NUM = '\\d+(?:\\.\\d+)?(?:\\s*[-–—+]\\s*(?!19\\d{2}|20\\d{2})\\d+(?:\\.\\d+)?(?!\\s*/\\s*\\d)|\\s*/\\s*\\d+)?'
  const isValidRatio = (a: string, b: string) => {
    const x = Number(a)
    const y = Number(b)
    return y > 0 && x >= 0 && x <= y
  }

  // Bản sao chỉ dùng để so khớp (không dùng chỉ số để cắt ngược lại chuỗi gốc r)
  const s = r
    .toLowerCase()
    .replace(
      new RegExp(`${B}\\d{1,4}\\s*[/.-]\\s*\\d{1,2}\\s*[/.-]\\s*\\d{2,4}${E}`, 'g'),
      ' '
    )
    .replace(
      new RegExp(
        `${B}((?:khởi chiếu|phát sóng|ra mắt|công chiếu|lịch chiếu|dự kiến|đã kết thúc|kết thúc|ngày|lúc|từ|đến)\\s*:?)\\s*\\d{1,2}\\s*[/.-]\\s*\\d{1,2}${E}`,
        'g'
      ),
      ' $1 '
    )
    .replace(
      new RegExp(
        `${B}(?:chưa|không|chẳng|no|not)(?:\\s+(?:có|hề|được|đầy đủ|đủ|bản|phải))*\\s+(?:hoàn tất|hoan tat|hoàn thành|hoan thanh|trọn bộ|tron bo|đủ bộ|du bo|kết thúc|ket thuc|full(?:\\s*[-–—]?\\s*f?hd)?|end|cập nhật|cap nhat|chiếu|phát sóng|vietsub|viet\\s*sub|thuyết minh|thuyet minh|lồng tiếng|long tieng|phụ đề|tập\\s*\\d+|tap\\s*\\d+)${E}`,
        'g'
      ),
      ' '
    )
    .replace(
      /(\d)(?=(?:vietsub|viet\s*sub|thuyết\s*minh|lồng\s*tiếng|bản\s*đẹp|chính\s*thức|hoàn\s*tất|hoàn\s*thành|trọn\s*bộ|đủ\s*bộ|đang\s*chiếu|sắp\s*chiếu|cập\s*nhật|trailer|teaser|full|end|fhd|hd|cam|ts)(?![a-zà-ỹ]))/g,
      '$1 '
    )
    .replace(
      /(vietsub|thuyết\s*minh|lồng\s*tiếng|full|end|fhd|hd)(?=(?:tập|tap|kỳ|ky|chương|chuong|hồi|hoi|phần|phan|mùa|mua|ep|episode|season|part|ss|s\d)(?:[\s\d]|$))/g,
      '$1 '
    )

  const hit = (re: string) => new RegExp(`${B}(?:${re})${E}`).test(s)
  const hasEnd = hit('end|hoàn tất|hoan tat|hoàn thành|hoan thanh|trọn bộ|tron bo|đủ bộ|du bo|đã kết thúc')

  // 1. Hoàn thành kèm tiến độ X/Y (x === y) hoặc tổng số đơn vị
  const fullRatio = s.match(
    new RegExp(`${B}(?:full|hoàn tất|hoan tat|hoàn thành|hoan thanh|trọn bộ|tron bo|đủ bộ|du bo|đã kết thúc)${SEP}*(\\d+)\\s*/\\s*(\\d+)${E}`)
  )
  if (fullRatio && isValidRatio(fullRatio[1], fullRatio[2]) && Number(fullRatio[1]) === Number(fullRatio[2])) {
    return `Full ${fullRatio[1]}/${fullRatio[2]}`
  }

  const fullUnit = s.match(
    new RegExp(`${B}(?:full|hoàn tất|hoan tat|hoàn thành|hoan thanh|trọn bộ|tron bo|đủ bộ|du bo|đã kết thúc)${SEP}*(\\d+)\\s*(?:tập|tap|ep|episode|kỳ|ky|chương|chuong|hồi|hoi)${E}`)
  )
  if (fullUnit && Number(fullUnit[1]) > 0) {
    return `Full ${fullUnit[1]}/${fullUnit[1]}`
  }

  // 2. Gộp mùa + tập (vd: S01E05, SS2 E12)
  const se = s.match(new RegExp(`${B}ss?(\\d{1,2})\\s*[-–—]?\\s*(?:ep?|tập|tap)\\s*(\\d+(?:\\.\\d+)?)${E}`))
  if (se) return `S${se[1]}E${se[2]}`

  // 3. Tập cuối & đơn vị phát sóng kèm số
  if (hit('(?:tập|tap|kỳ|ky|chương|chuong|hồi|hoi)\\s*cuối')) return 'Tập cuối'

  const unitLabels: Record<string, string> = {
    tập: 'Tập', tap: 'Tập', ep: 'Tập', episode: 'Tập',
    kỳ: 'Kỳ', ky: 'Kỳ',
    chương: 'Chương', chuong: 'Chương',
    hồi: 'Hồi', hoi: 'Hồi',
  }

  const ep = s.match(new RegExp(`${B}(tập|tap|ep|episode|kỳ|ky|chương|chuong|hồi|hoi)\\s*(${NUM})${E}`))
  if (ep) {
    const num = ep[2].replace(/\s+/g, '')
    if (num.includes('/')) {
      const [a, b] = num.split('/')
      if (isValidRatio(a, b)) {
        if (hasEnd && Number(a) === Number(b)) return `Full ${num}`
        return `${unitLabels[ep[1]]} ${num}`
      }
    } else {
      const label = `${unitLabels[ep[1]]} ${num}`
      return hasEnd ? `${label} End` : label
    }
  }

  const epRev = s.match(new RegExp(`${B}(\\d+(?:\\.\\d+)?)\\s*(tập|tap|kỳ|ky|chương|chuong|hồi|hoi)${E}`))
  if (epRev) {
    return hasEnd ? `Full ${epRev[1]}/${epRev[1]}` : `${epRev[1]} ${unitLabels[epRev[2]].toLowerCase()}`
  }

  const so = s.match(new RegExp(`${B}số\\s*(${NUM})${E}`))
  if (so && so.index !== undefined) {
    const num = so[1].replace(/\s+/g, '')
    const ratioOk = !num.includes('/') || isValidRatio(...(num.split('/') as [string, string]))
    const before = s.slice(0, so.index)
    const after = s.slice(so.index + so[0].length)
    const isBadBefore = new RegExp(`(?:^|${SEP})(?:mã|phim|top|hạng|thứ|đứng|xếp|chỉ|bảng)${SEP}*$`).test(before)
    const isBadAfter = /^\s*(?:việt nam|thế giới|châu á|hàn quốc|trung quốc|nhật bản|âu mỹ|toàn cầu|phòng vé|rating|doanh thu|box office)/.test(after)
    if (ratioOk && !isBadBefore && !isBadAfter) return `Số ${num}`
  }

  // 4. Phần / Mùa / Season / Part / SS / S
  const seasonLabels: Record<string, string> = {
    phần: 'Phần', phan: 'Phần', part: 'Phần',
    mùa: 'Mùa', mua: 'Mùa', season: 'Mùa',
  }
  const season = s.match(new RegExp(`${B}(phần|phan|mùa|mua|season|part)\\s*(\\d+)${E}`))
  if (season) return `${seasonLabels[season[1]]} ${season[2]}`

  const ss = s.match(new RegExp(`${B}(ss|s)\\s*(\\d{1,2})${E}`))
  if (ss) return `${ss[1].toUpperCase()}${ss[2]}`

  // 5. Trạng thái (ưu tiên trailer/teaser/sắp chiếu trước full)
  const statusMap: [string, string][] = [
    ['trailer', 'Trailer'],
    ['teaser', 'Teaser'],
    ['sắp chiếu|sap chieu', 'Sắp chiếu'],
    ['hoàn tất|hoan tat|hoàn thành|hoan thanh', 'Hoàn tất'],
    ['trọn bộ|tron bo|đủ bộ|du bo', 'Trọn bộ'],
    ['đã kết thúc|kết thúc|ket thuc', 'Kết thúc'],
    ['end', 'End'],
    ['full(?!\\s*[-–—_/]?\\s*(?:f?hd|[248]k|\\d{3,4}p|trailer|teaser|preview|cut|ver|version|ost|mv|album))', 'Full'],
  ]
  for (const [pattern, label] of statusMap) {
    if (hit(pattern)) return label
  }

  // 6. Tiến độ X/Y đứng riêng
  const ratio = s.match(new RegExp(`${B}(\\d+)\\s*/\\s*(\\d+)${E}`))
  if (ratio && isValidRatio(ratio[1], ratio[2])) return `${ratio[1]}/${ratio[2]}`

  // 7. Chất lượng kèm độ phân giải
  const hd = s.match(new RegExp(`${B}(full\\s*[-–—]?\\s*hd|fhd|hd)\\s*(\\d{3,4}p)${E}`))
  if (hd) return `${hd[1] === 'hd' ? 'HD' : 'FHD'} ${hd[2]}`

  // 8. Âm thanh / phụ đề -> trạng thái chiếu -> chất lượng
  const qualityMap: [string, string][] = [
    ['lồng tiếng|long tieng', 'Lồng tiếng'],
    ['thuyết minh|thuyet minh', 'Thuyết minh'],
    ['viet\\s*sub', 'Vietsub'],
    ['đang cập nhật|dang cap nhat', 'Cập nhật'],
    ['đang chiếu|dang chieu', 'Đang chiếu'],
    ['bản chính thức|chính thức', 'Chính thức'],
    ['4k', '4K'],
    ['2k', '2K'],
    ['full\\s*[-–—]?\\s*hd|fhd', 'Full HD'],
    ['1080p', '1080p'],
    ['720p', '720p'],
    ['bản đẹp|ban dep', 'Bản đẹp'],
    ['hd', 'HD'],
    ['cam', 'CAM'],
    ['ts', 'TS'],
    ['tc', 'TC'],
  ]
  for (const [pattern, label] of qualityMap) {
    if (hit(pattern)) return label
  }

  return chars.slice(0, 8).join('').trimEnd() + '…'
})

const metaText = computed(() => {
  const year = String(props.item?.year ?? '').slice(0, 4)
  const area = String(props.item?.area ?? '').split(',')[0]
  const parts = [year || 'Không rõ', area || 'Không rõ']
  if (props.showClass && props.item?.cName) parts.push(String(props.item.cName))
  return parts.join(' · ')
})

</script>

<style scoped>
.poster-card {
  display: block;
  width: 100%;
  cursor: pointer;
  transition: transform .26s var(--ease);
}

.poster-card:hover {
  transform: translateY(-4px);
}

.poster-card__media {
  position: relative;
  width: 100%;
  aspect-ratio: 2 / 3;
  border-radius: var(--r-sm);
  overflow: hidden;
  background: var(--surface-2);
  box-shadow: inset 0 0 0 1px rgb(var(--shadow-color) / .08);
  transition: box-shadow .26s var(--ease);
}

.poster-card:hover .poster-card__media,
.poster-card:focus-visible .poster-card__media {
  box-shadow: inset 0 0 0 1px rgb(var(--glow-rgb) / .45), 0 18px 36px -22px rgb(var(--shadow-color) / .8);
}

.poster-card__img {
  position: absolute;
  inset: 0;
  visibility: hidden;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform .5s var(--ease);
}

.poster-card__img.is-loaded {
  visibility: visible;
}

.poster-card:hover .poster-card__img {
  transform: scale(1.05);
}

.poster-card__fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  font-family: var(--font-display);
  font-size: 42px;
  color: var(--fg-subtle);
  background: var(--surface-2);
}

.badge {
  position: absolute;
  display: inline-flex;
  align-items: center;
  gap: .2rem;
  padding: 2px 7px;
  font-size: 12px;
  line-height: 1.5;
  font-weight: 500;
  color: #fff;
  border-radius: var(--r-xs);
  background: rgb(0 0 0 / .55);
  backdrop-filter: blur(6px);
}

.badge--score {
  top: 8px;
  right: 8px;
  color: #FFE7B4;
  border-radius: var(--r-full);
}

.badge--state {
  bottom: 8px;
  left: 8px;
  display: block;
  font-size: 12px;
  font-weight: 500;
  background: rgb(20 17 15 / .88);
  backdrop-filter: none;
  max-width: calc(100% - 16px);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.poster-card__title {
  margin-top: .65rem;
  padding-inline: 2px;
  font-size: 14.5px;
  font-weight: 600;
  color: var(--fg);
  transition: color .2s var(--ease);
}

.poster-card:hover .poster-card__title {
  color: var(--accent);
}

.poster-card__meta {
  margin-top: 2px;
  padding-inline: 2px;
  font-size: 12px;
  color: var(--fg-subtle);
}
</style>
