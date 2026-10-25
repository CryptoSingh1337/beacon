<script setup lang="ts">
import { getLocalTimeZone, parseAbsoluteToLocal, toCalendarDate, toZoned } from '@internationalized/date'
import type { DateValue } from '@internationalized/date'

const { disabled = false } = defineProps<{
  disabled?: boolean
}>()

const model = defineModel<string>()
const open = ref(false)

const dateTime = computed({
  get: () => model.value ? parseAbsoluteToLocal(model.value) : undefined,
  set: (value: DateValue | null | undefined) => {
    model.value = value ? toZoned(value, getLocalTimeZone()).toAbsoluteString() : undefined
  }
})

const date = computed({
  get: () => dateTime.value && toCalendarDate(dateTime.value),
  set: (value: DateValue | undefined) => {
    if (value) {
      dateTime.value = dateTime.value?.set({ year: value.year, month: value.month, day: value.day }) ?? value
    }
    open.value = false
  }
})
</script>

<template>
  <UInputDate
    v-model="dateTime"
    granularity="minute"
    hide-time-zone
    :disabled="disabled"
    :ui="{ base: disabled ? undefined : 'pe-16', trailing: 'gap-2' }"
  >
    <template
      v-if="!disabled"
      #trailing
    >
      <UButton
        v-if="dateTime"
        icon="i-lucide-x"
        aria-label="Clear"
        color="neutral"
        variant="link"
        size="sm"
        class="px-0"
        @click="dateTime = undefined"
      />

      <UPopover
        v-model:open="open"
        :content="{ align: 'end' }"
      >
        <UButton
          icon="i-lucide-calendar"
          aria-label="Pick a date"
          color="neutral"
          variant="link"
          size="sm"
          class="px-0"
        />

        <template #content>
          <UCalendar
            v-model="date"
            prevent-deselect
            class="p-2"
          />
        </template>
      </UPopover>
    </template>
  </UInputDate>
</template>
