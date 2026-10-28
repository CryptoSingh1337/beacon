<script setup lang="ts">
defineProps<{
  on: boolean
}>()
</script>

<template>
  <span
    aria-hidden="true"
    class="inline-flex h-4 w-7 shrink-0 items-center rounded-full p-0.5 transition-colors"
    :class="on ? 'bg-primary' : 'bg-accented ring ring-inset ring-accented'"
  >
    <span
      class="size-3 rounded-full bg-white shadow-sm transition-transform"
      :class="on && 'translate-x-3'"
    />
  </span>
</template>
