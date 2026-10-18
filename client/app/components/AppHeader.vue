<script setup lang="ts">
import type { NavigationMenuItem } from '@nuxt/ui'

const items: NavigationMenuItem[] = [
  { label: 'How it works', to: '#how-it-works', active: false },
  { label: 'Rule language', to: '#rules', active: false },
  { label: 'Features', to: '#features', active: false },
  { label: 'Roadmap', to: '#roadmap', active: false }
]
</script>

<template>
  <UHeader title="Beacon">
    <template #title>
      <AppLogo />
    </template>

    <UNavigationMenu
      :items="items"
      variant="link"
    />

    <template #right>
      <UColorModeButton />

      <UButton
        :to="repoLinks.repository"
        target="_blank"
        icon="i-simple-icons-github"
        aria-label="Beacon on GitHub"
        color="neutral"
        variant="ghost"
      />

      <UButton
        :to="repoLinks.gettingStarted"
        target="_blank"
        label="Get started"
        class="hidden sm:inline-flex"
      />
    </template>

    <template #body>
      <UNavigationMenu
        :items="items"
        orientation="vertical"
        class="-mx-2.5"
      />

      <UButton
        :to="repoLinks.gettingStarted"
        target="_blank"
        label="Get started"
        trailing-icon="i-lucide-arrow-right"
        block
        class="mt-6"
      />
    </template>
  </UHeader>
</template>
