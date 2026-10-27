<script setup lang="ts">
const token = defineModel<string>({ required: true })

const colorMode = useColorMode()
const turnstile = useTemplateRef('turnstile')

function reset() {
  token.value = ''
  turnstile.value?.reset()
}

defineExpose({ reset })
</script>

<template>
  <NuxtTurnstile
    :key="colorMode.value"
    ref="turnstile"
    v-model="token"
    :options="{ theme: colorMode.value === 'dark' ? 'dark' : 'light', size: 'flexible' }"
    class="min-h-[65px]"
  />
</template>
