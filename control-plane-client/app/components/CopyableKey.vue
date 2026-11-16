<script setup lang="ts">
const { value, block = false } = defineProps<{
  value: string
  block?: boolean
}>()

const copied = ref(false)
let timeout: ReturnType<typeof setTimeout> | undefined

async function copy() {
  await navigator.clipboard.writeText(value)
  copied.value = true
  clearTimeout(timeout)
  timeout = setTimeout(() => {
    copied.value = false
  }, 2000)
}

onBeforeUnmount(() => clearTimeout(timeout))
</script>

<template>
  <UButton
    :label="value"
    :trailing-icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
    :aria-label="`Copy ${value}`"
    color="neutral"
    variant="subtle"
    :size="block ? 'lg' : 'xs'"
    :block="block"
    :class="['max-w-full font-mono', { 'justify-between': block }]"
    :ui="{ trailingIcon: copied ? 'text-success' : 'text-dimmed' }"
    @click.prevent="copy"
  />
</template>
