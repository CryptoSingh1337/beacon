<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'

const { organization, items, block = false } = defineProps<{
  organization?: OrganizationWithRole
  items: DropdownMenuItem[][]
  block?: boolean
}>()
</script>

<template>
  <UDropdownMenu
    :items="items"
    :content="{ align: 'start' }"
    :ui="{ content: block ? 'w-(--reka-dropdown-menu-trigger-width)' : 'w-64' }"
  >
    <UButton
      color="neutral"
      variant="ghost"
      trailing-icon="i-lucide-chevrons-up-down"
      :aria-label="organization ? `Switch organization, current organization ${organization.name}` : 'Select an organization'"
      class="min-w-0 font-semibold text-highlighted data-[state=open]:bg-elevated"
      :class="{ 'w-full': block }"
      :ui="{ trailingIcon: 'text-dimmed' }"
    >
      <UAvatar
        v-if="organization"
        v-bind="tileAvatar(organization)"
        size="2xs"
      />
      <UIcon
        v-else
        name="i-lucide-building-2"
        class="size-4 text-muted"
      />
      <span
        class="truncate"
        :class="block ? 'flex-1 text-start' : 'max-w-48'"
      >{{ organization?.name ?? 'Select an organization' }}</span>
    </UButton>
  </UDropdownMenu>
</template>
