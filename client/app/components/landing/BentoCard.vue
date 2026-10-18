<script setup lang="ts">
defineProps<{
  icon: string
  title: string
  description: string
}>()
</script>

<template>
  <li class="group flex flex-col overflow-hidden rounded-2xl border border-default bg-default transition-colors hover:border-(--ui-border-accented)">
    <div
      aria-hidden="true"
      class="flex min-h-44 flex-1 items-center justify-center bg-muted/40 p-6"
    >
      <slot />
    </div>

    <div class="border-t border-default p-6">
      <h3 class="flex items-center gap-2 font-semibold text-highlighted">
        <UIcon
          :name="icon"
          class="size-4.5 shrink-0 text-primary"
        />
        {{ title }}
      </h3>
      <p class="mt-2 text-sm/6 text-pretty text-muted">
        {{ description }}
      </p>
    </div>
  </li>
</template>
