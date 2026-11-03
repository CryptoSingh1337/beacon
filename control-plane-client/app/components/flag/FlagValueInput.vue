<script setup lang="ts">
const { type } = defineProps<{
  type: FlagType
}>()

const value = defineModel<string>({ required: true })
</script>

<template>
  <USelect
    v-if="type === 'BOOLEAN'"
    v-model="value"
    :items="['true', 'false']"
    class="w-32"
    :ui="{ base: 'font-mono', item: 'font-mono' }"
  />
  <UInput
    v-else-if="type === 'STRING'"
    v-model="value"
    placeholder="blue"
    class="w-full"
  />
  <UInput
    v-else-if="type === 'NUMBER'"
    v-model="value"
    inputmode="decimal"
    placeholder="4.5"
    class="w-full sm:w-48"
    spellcheck="false"
    :ui="{ base: 'font-mono' }"
  />
  <UTextarea
    v-else
    v-model="value"
    :rows="3"
    autoresize
    class="w-full"
    spellcheck="false"
    :ui="{ base: 'font-mono' }"
  />
</template>
