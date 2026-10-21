<script setup lang="ts">
useSeoMeta({ title: 'Dashboard' })
definePageMeta({
  layout: 'dashboard'
})
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar title="Dashboard" />
    </template>

    <template #body>
      <UEmpty
        icon="i-lucide-folder-kanban"
        title="No projects yet"
        description="Your projects and their environments will show up here."
        class="flex-1"
      />
    </template>
  </UDashboardPanel>
</template>
