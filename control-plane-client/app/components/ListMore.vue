<script setup lang="ts">
import { useElementVisibility } from '@vueuse/core'

const { hasNextPage, loading } = defineProps<{
  hasNextPage: boolean
  loading: boolean
}>()

const emit = defineEmits<{
  load: []
}>()

const sentinel = useTemplateRef('sentinel')
const visible = useElementVisibility(sentinel)

function inView() {
  const rect = sentinel.value?.getBoundingClientRect()
  return !!rect && rect.top < window.innerHeight && rect.bottom > 0
}

watch([visible, () => hasNextPage, () => loading], async () => {
  await nextTick()
  if (visible.value && hasNextPage && !loading && inView()) {
    emit('load')
  }
})
</script>

<template>
  <div
    v-if="hasNextPage"
    ref="sentinel"
    class="flex justify-center py-4"
  >
    <UIcon
      v-if="loading"
      name="i-lucide-loader-circle"
      class="size-5 animate-spin text-muted"
    />
  </div>
</template>
