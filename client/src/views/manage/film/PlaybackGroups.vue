<template>
  <div class="play-groups">
    <details v-for="(group, gi) in modelValue" :key="gi" class="play-group" :open="modelValue.length === 1">
      <summary>Nhóm {{ gi + 1 }} · {{ names?.[gi] || (download ? 'Địa chỉ tải xuống' : 'Nguồn phát chưa đặt tên') }} · {{ group.length }} tập</summary>
      <div class="play-group__body">
        <div class="admin-toolbar">
          <UiInput v-if="names" :model-value="names[gi]" :aria-label="`Tên nguồn phát của nhóm ${gi + 1}`"
                   placeholder="Tên nguồn phát, ví dụ jlplayer" @update:model-value="setName(gi, String($event))"/>
          <UiButton size="sm" variant="danger" @click="removeGroup(gi)">Loại bỏ nhóm này</UiButton>
        </div>
        <div class="play-group__items">
          <div v-for="(item, ii) in group" :key="ii" class="play-group__item">
            <UiInput :model-value="item.episode" :aria-label="`Tên tập ${ii + 1} của nhóm ${gi + 1}`" placeholder="Tên tập"
                     @update:model-value="setItem(gi, ii, 'episode', String($event))"/>
            <UiInput :model-value="item.link" :aria-label="`Địa chỉ tập ${ii + 1} của nhóm ${gi + 1}`" placeholder="Địa chỉ HTTP(S) đầy đủ"
                     @update:model-value="setItem(gi, ii, 'link', String($event))"/>
            <UiButton size="sm" icon="delete" :title="`Loại bỏ tập ${ii + 1}`" @click="removeItem(gi, ii)"/>
          </div>
          <p v-if="!group.length" class="subtle">Nhóm này chưa có địa chỉ, bạn có thể thêm một tập hoặc loại bỏ nhóm này.</p>
        </div>
        <UiButton size="sm" icon="plus" @click="addItem(gi)">Thêm một tập</UiButton>
      </div>
    </details>
    <UiButton size="sm" icon="plus" @click="addGroup">{{ download ? 'Thêm nhóm tải xuống' : 'Thêm nhóm phát' }}</UiButton>
  </div>
</template>

<script setup lang="ts">
import { UiButton, UiInput } from '@/components/ui'
export type PlayItem = { episode: string, link: string }
const props = defineProps<{ modelValue: PlayItem[][], names?: string[], download?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [PlayItem[][]], 'update:names': [string[]] }>()
const copy = () => props.modelValue.map((g) => g.map((i) => ({ ...i })))
const setName = (gi: number, value: string) => {
  const names = [...(props.names || [])]
  names[gi] = value
  emit('update:names', names)
}
const setItem = (gi: number, ii: number, key: keyof PlayItem, value: string) => {
  const groups = copy()
  groups[gi][ii][key] = value
  emit('update:modelValue', groups)
}
const addItem = (gi: number) => {
  const groups = copy()
  groups[gi].push({ episode: `Tập ${groups[gi].length + 1}`, link: '' })
  emit('update:modelValue', groups)
}
const removeItem = (gi: number, ii: number) => {
  const groups = copy()
  groups[gi].splice(ii, 1)
  emit('update:modelValue', groups)
}
const addGroup = () => {
  emit('update:modelValue', [...copy(), [{ episode: 'Tập 1', link: '' }]])
  if (props.names) emit('update:names', [...props.names, ''])
}
const removeGroup = (gi: number) => {
  const groups = copy()
  groups.splice(gi, 1)
  emit('update:modelValue', groups)
  if (props.names) emit('update:names', props.names.filter((_, i) => i !== gi))
}
</script>

<style scoped>
.play-groups { display: grid; gap: .75rem; width: 100%; }
.play-group summary { cursor: pointer; font-weight: 500; color: var(--fg); padding: .5rem 0; }
.play-group__body { display: grid; gap: .75rem; }
.play-group__items { max-height: 360px; overflow-y: auto; display: grid; gap: .5rem; padding: 2px; }
.play-group__item { display: grid; grid-template-columns: minmax(90px, 1fr) minmax(160px, 3fr) auto; gap: .5rem; }
@media (max-width: 600px) {
  .play-group__item { grid-template-columns: minmax(0, 1fr) auto; }
  .play-group__item > :nth-child(2) { grid-column: 1; grid-row: 2; }
  .play-group__item > :nth-child(3) { grid-column: 2; grid-row: 1 / 3; }
}
</style>
