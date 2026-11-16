<script setup lang="ts">
import type { BadgeProps } from '@nuxt/ui'

export interface BadgeSummaryItem {
  key: string | number
  label: string
  color?: BadgeProps['color']
  icon?: string
  hint?: string
}

const { items, max = 2, mono = false } = defineProps<{
  items: BadgeSummaryItem[]
  max?: number
  mono?: boolean
}>()

const shown = computed(() => items.slice(0, max))
const rest = computed(() => items.slice(max).map(item => item.hint ? `${item.hint} ${item.label}` : item.label).join(', '))
</script>

<template>
  <div class="flex min-w-0 items-center gap-1">
    <template
      v-for="item in shown"
      :key="item.key"
    >
      <span
        v-if="item.hint"
        class="sr-only"
      >{{ item.hint }}</span>
      <UBadge
        :label="item.label"
        :title="item.label"
        :color="item.color"
        :icon="item.icon"
        class="max-w-56 min-w-0"
        :class="{ 'font-mono': mono }"
      />
    </template>

    <template v-if="items.length > max">
      <UTooltip
        :text="rest"
        :content="{ side: 'top' }"
        :ui="{ content: 'h-auto max-w-sm py-1.5', text: ['whitespace-normal', mono && 'font-mono'] }"
      >
        <UBadge
          :label="`+${items.length - max}`"
          variant="outline"
          class="shrink-0 font-mono tabular-nums"
          aria-hidden="true"
        />
      </UTooltip>
      <span class="sr-only">and {{ rest }}</span>
    </template>
  </div>
</template>
