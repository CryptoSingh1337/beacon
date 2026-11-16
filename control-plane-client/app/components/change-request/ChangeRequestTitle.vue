<script setup lang="ts">
const { title } = defineProps<{
  title: ChangeRequestTitleParts
}>()
</script>

<template>
  <span :title="`${title.before}${title.target}${title.after}`">{{ title.before }}<span :class="{ 'font-mono': title.mono }">{{ title.target }}</span>{{ title.after }}</span>
</template>
