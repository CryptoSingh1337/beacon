<script setup lang="ts">
const { confirmLabel = 'Delete', confirmText } = defineProps<{
  title: string
  description: string
  confirmLabel?: string
  confirmText?: string
}>()

const emit = defineEmits<{
  close: [confirmed: boolean]
}>()

const typed = ref('')
const confirmable = computed(() => !confirmText || typed.value === confirmText)
</script>

<template>
  <UModal
    :title="title"
    :description="description"
  >
    <template
      v-if="confirmText || $slots.default"
      #body
    >
      <slot />

      <UFormField
        v-if="confirmText"
        :label="`Type ${confirmText} to confirm`"
      >
        <UInput
          v-model="typed"
          autocomplete="off"
          class="w-full"
          spellcheck="false"
          :ui="{ base: 'font-mono' }"
        />
      </UFormField>
    </template>

    <template #footer>
      <UButton
        label="Cancel"
        color="neutral"
        variant="subtle"
        @click="emit('close', false)"
      />

      <UButton
        :label="confirmLabel"
        color="error"
        :disabled="!confirmable"
        @click="emit('close', true)"
      />
    </template>
  </UModal>
</template>
