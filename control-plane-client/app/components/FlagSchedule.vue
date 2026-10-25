<script setup lang="ts">
const { flag } = defineProps<{
  flag: Flag
}>()

const schedule = computed(() => {
  if (Date.parse(flag.starts_at) > Date.now()) {
    return { label: 'Starts', date: flag.starts_at }
  }
  if (flag.ends_at) {
    return { label: isExpired(flag.ends_at) ? 'Ended' : 'Ends', date: flag.ends_at }
  }
  return undefined
})
</script>

<template>
  <p
    v-if="schedule"
    class="text-xs text-muted"
  >
    {{ schedule.label }}
    <NuxtTime
      :datetime="schedule.date"
      date-style="medium"
    />
  </p>
</template>
