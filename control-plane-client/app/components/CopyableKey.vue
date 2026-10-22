<script setup lang="ts">
const { value } = defineProps<{
  value: string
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
    size="xs"
    class="font-mono"
    :ui="{ trailingIcon: copied ? 'text-success' : 'text-dimmed' }"
    @click.prevent="copy"
  />
</template>
