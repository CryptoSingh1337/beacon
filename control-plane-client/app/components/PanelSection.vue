<script setup lang="ts">
const { title, description, flush, fill, scroll } = defineProps<{
  title?: string
  description?: string
  flush?: boolean
  fill?: boolean
  scroll?: boolean
}>()

const slots = defineSlots<{
  header?: () => unknown
  actions?: () => unknown
  bar?: () => unknown
  default?: () => unknown
}>()

const hasHeader = computed(() => !!title || !!slots.header || !!slots.actions)

const scroller = useTemplateRef<HTMLElement>('scroller')

defineExpose({ scroller })
</script>

<template>
  <section
    class="border-b border-default bg-default"
    :class="{ 'flex flex-1 flex-col': fill, 'flex min-h-0 flex-col': scroll }"
  >
    <div
      v-if="hasHeader"
      class="flex min-h-11 flex-wrap items-center gap-x-3 gap-y-2 px-4 pt-3 pb-2 sm:px-6"
    >
      <slot name="header">
        <div class="flex min-w-0 flex-wrap items-baseline gap-x-2">
          <h2 class="text-sm font-semibold text-highlighted">
            {{ title }}
          </h2>
          <p
            v-if="description"
            class="text-sm text-muted"
          >
            {{ description }}
          </p>
        </div>
      </slot>

      <div
        v-if="slots.actions"
        class="ms-auto flex shrink-0 items-center gap-2"
      >
        <slot name="actions" />
      </div>
    </div>

    <slot name="bar" />

    <div
      v-if="scroll"
      ref="scroller"
      class="flex min-h-0 flex-1 flex-col overflow-auto *:data-[slot=root]:overflow-visible"
    >
      <slot />
    </div>

    <slot v-else-if="flush" />

    <div
      v-else
      class="px-4 pb-5 sm:px-6"
      :class="hasHeader ? 'pt-2' : 'pt-5'"
    >
      <slot />
    </div>
  </section>
</template>
