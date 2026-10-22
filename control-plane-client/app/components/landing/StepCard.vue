<script setup lang="ts">
defineProps<{
  step: number
  title: string
  description: string
}>()
</script>

<template>
  <li class="relative flex flex-col overflow-hidden rounded-2xl border border-default bg-default">
    <div
      aria-hidden="true"
      class="relative flex h-48 items-center justify-center overflow-hidden border-b border-default bg-muted/50 px-6"
    >
      <slot />
    </div>

    <div class="p-6">
      <span class="font-mono text-xs font-medium text-primary">0{{ step }}</span>
      <h3 class="mt-2 text-lg font-semibold text-highlighted">
        {{ title }}
      </h3>
      <p class="mt-2 text-sm/6 text-muted">
        {{ description }}
      </p>
    </div>
  </li>
</template>
