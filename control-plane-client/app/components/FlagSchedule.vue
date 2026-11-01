<script setup lang="ts">
const { flag } = defineProps<{
  flag: Flag
}>()

const schedule = computed(() => flagSchedule(flag))
</script>

<template>
  <p
    v-if="schedule"
    class="text-muted"
  >
    {{ schedule.label }}
    <NuxtTime
      :datetime="schedule.date"
      date-style="medium"
    />
  </p>
</template>
