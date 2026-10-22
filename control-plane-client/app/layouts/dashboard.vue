<script setup lang="ts">
import type { DropdownMenuItem, NavigationMenuItem } from '@nuxt/ui'

const { user, clear } = useUserSession()

const links: NavigationMenuItem[] = [
  { label: 'Dashboard', icon: 'i-lucide-layout-dashboard', to: '/dashboard' }
]

const userMenuItems = computed<DropdownMenuItem[][]>(() => [
  [{ label: user.value?.email, type: 'label' }],
  [
    { label: 'Account', icon: 'i-lucide-user', to: '/account' },
    { label: 'Sign out', icon: 'i-lucide-log-out', onSelect: signOut }
  ]
])

async function signOut() {
  await clear()
  await navigateTo('/')
}
</script>

<template>
  <UDashboardGroup>
    <UDashboardSidebar>
      <template #header>
        <ULink to="/">
          <AppLogo />
        </ULink>
      </template>

      <UNavigationMenu
        :items="links"
        orientation="vertical"
      />

      <template #footer>
        <UDropdownMenu
          v-if="user"
          :items="userMenuItems"
        >
          <UButton
            :avatar="{ src: user.image, alt: user.name, loading: 'lazy' }"
            :label="user.name"
            aria-label="Account menu"
            color="neutral"
            variant="ghost"
            block
            class="justify-start"
          />
        </UDropdownMenu>

        <UColorModeButton />
      </template>
    </UDashboardSidebar>

    <slot />
  </UDashboardGroup>
</template>
