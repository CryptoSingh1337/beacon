<script setup lang="ts">
const { expression, checks } = defineProps<{
  expression: string
  checks?: Map<string, RuleCheck>
}>()

const problems = computed(() => {
  const check = checks?.get(expression.trim())
  return [
    ...check?.error ? [{ icon: 'i-lucide-circle-x', color: 'text-error', message: check.error }] : [],
    ...check?.warnings.map(warning => ({ icon: 'i-lucide-triangle-alert', color: 'text-warning', message: warning.message })) ?? []
  ]
})
</script>

<template>
  <ul
    v-if="problems.length"
    class="flex flex-col gap-1 text-xs text-default"
    aria-live="polite"
  >
    <li
      v-for="problem in problems"
      :key="problem.message"
      class="flex items-start gap-1.5"
    >
      <UIcon
        :name="problem.icon"
        class="mt-0.5 size-3.5 shrink-0"
        :class="problem.color"
      />
      <span class="min-w-0 break-words">{{ problem.message }}</span>
    </li>
  </ul>
</template>
