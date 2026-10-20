<script setup lang="ts">
import type { FooterColumn } from '@nuxt/ui'

const columns: FooterColumn[] = [{
  label: 'Product',
  children: sectionLinks
}, {
  label: 'Resources',
  children: [
    { label: 'README', to: repoLinks.repository, target: '_blank' },
    { label: 'Rule grammar', to: repoLinks.grammar, target: '_blank' },
    { label: 'Evaluation engine', to: repoLinks.evaluationEngine, target: '_blank' },
    { label: 'Benchmarks', to: repoLinks.benchmarks, target: '_blank' }
  ]
}]

const year = new Date().getFullYear()
</script>

<template>
  <UFooter :ui="{ top: 'border-b border-default' }">
    <template #top>
      <UContainer>
        <UFooterColumns :columns="columns">
          <template #left>
            <AppLogo />

            <p class="mt-4 max-w-xs text-sm/6 text-muted">
              Feature flags with rules you can read, pushed to every service the moment they change.
            </p>
          </template>
        </UFooterColumns>
      </UContainer>
    </template>

    <template #left>
      <p class="text-sm text-muted">
        © {{ year }} Beacon. Written in Go.
      </p>
    </template>

    <template #right>
      <UButton
        :to="repoLinks.repository"
        target="_blank"
        icon="i-simple-icons-github"
        aria-label="Beacon on GitHub"
        color="neutral"
        variant="ghost"
      />
    </template>
  </UFooter>
</template>
