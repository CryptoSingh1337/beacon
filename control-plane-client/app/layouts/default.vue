<script setup lang="ts">
useHead({
  htmlAttrs: { class: 'landing' }
})
</script>

<template>
  <div>
    <AppHeader />
    <UMain>
      <slot />
    </UMain>
    <AppFooter />
  </div>
</template>
