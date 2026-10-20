<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'

const { user, clear } = useUserSession()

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
  <UHeader title="Beacon">
    <template #title>
      <AppLogo />
    </template>

    <UNavigationMenu
      :items="sectionLinks"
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

      <AuthState v-slot="{ loggedIn }">
        <UDropdownMenu
          v-if="loggedIn && user"
          :items="userMenuItems"
        >
          <UButton
            aria-label="Account menu"
            color="neutral"
            variant="ghost"
          >
            <UAvatar
              :src="user.image"
              :alt="user.name"
              size="sm"
              loading="lazy"
            />
          </UButton>
        </UDropdownMenu>

        <template v-else>
          <UButton
            to="/login"
            label="Log in"
            color="neutral"
            variant="ghost"
            class="hidden sm:inline-flex"
          />

          <UButton
            to="/signup"
            label="Sign up"
            class="hidden sm:inline-flex"
          />
        </template>
      </AuthState>
    </template>

    <template #body>
      <UNavigationMenu
        :items="sectionLinks"
        orientation="vertical"
        class="-mx-2.5"
      />

      <AuthState v-slot="{ loggedIn }">
        <div
          v-if="!loggedIn"
          class="mt-6 flex flex-col gap-2"
        >
          <UButton
            to="/login"
            label="Log in"
            color="neutral"
            variant="subtle"
            block
          />

          <UButton
            to="/signup"
            label="Sign up"
            block
          />
        </div>
      </AuthState>
    </template>
  </UHeader>
</template>
