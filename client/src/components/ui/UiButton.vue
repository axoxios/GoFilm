<template>
  <button
      :type="nativeType"
      class="ui-btn"
      :class="[`ui-btn--${variant}`, { 'ui-btn--sm': size === 'sm', 'ui-btn--circle': circle }]"
      :disabled="disabled || loading"
      :title="title"
      :aria-label="circle ? title : undefined"
  >
    <span v-if="loading" class="ui-btn__spin"/>
    <UiIcon v-else-if="icon" :name="icon" :size="size === 'sm' ? 14 : 15"/>
    <slot/>
  </button>
</template>

<script setup lang="ts">
import UiIcon from './UiIcon.vue'

withDefaults(defineProps<{
  variant?: 'default' | 'primary' | 'danger' | 'success' | 'text'
  size?: 'sm' | 'md'
  icon?: string
  circle?: boolean
  loading?: boolean
  disabled?: boolean
  title?: string
  nativeType?: 'button' | 'submit'
}>(), {
  variant: 'default',
  size: 'md',
  nativeType: 'button',
})
</script>
