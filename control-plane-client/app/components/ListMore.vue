<script setup lang="ts">
import { useIntersectionObserver } from '@vueuse/core'

const { hasNextPage, loading } = defineProps<{
  hasNextPage: boolean
  loading: boolean
}>()

const emit = defineEmits<{
  load: []
}>()

useIntersectionObserver(useTemplateRef('sentinel'), (entries) => {
  if (entries.some(entry => entry.isIntersecting)) {
    emit('load')
  }
})
</script>

<template>
  <div
    v-if="hasNextPage"
    class="flex justify-center py-4"
  >
    <UIcon
      v-if="loading"
      name="i-lucide-loader-circle"
      class="size-5 animate-spin text-muted"
    />
    <div
      v-else
      ref="sentinel"
      class="size-5"
    />
  </div>
</template>
