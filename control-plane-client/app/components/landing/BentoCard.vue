<script setup lang="ts">
defineProps<{
  icon: string
  title: string
  description: string
}>()
</script>

<template>
  <li class="flex flex-col bg-default lg:row-span-2 lg:grid lg:grid-rows-subgrid lg:gap-0">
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
      <p class="mt-2 max-w-2xl text-sm/6 text-pretty text-muted">
        {{ description }}
      </p>
    </div>
  </li>
</template>
