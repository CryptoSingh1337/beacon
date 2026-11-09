<script setup lang="ts">
const { title } = defineProps<{
  title: ChangeRequestTitleParts
}>()
</script>

<template>
  <span>{{ title.before }}<span :class="{ 'font-mono': title.mono }">{{ title.target }}</span>{{ title.after }}</span>
</template>
