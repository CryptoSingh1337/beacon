<script setup lang="ts">
import type { NuxtError } from '#app'

const { error } = defineProps<{
  error: NuxtError
}>()

const route = useRoute()
const { loggedIn } = useUserSession()

const links = computed(() => [
  ...(error.status === 404 ? [] : [{ label: 'Try again', icon: 'i-lucide-rotate-cw', onClick: () => clearError({ redirect: route.fullPath }) }]),
  { label: 'Back to projects', color: 'neutral' as const, variant: 'subtle' as const, onClick: () => clearError({ redirect: '/dashboard' }) }
])
</script>

<template>
  <UApp :toaster="{ expand: false }">
    <NuxtLayout
      v-if="loggedIn"
      name="dashboard"
    >
      <UDashboardPanel>
        <template #header>
          <UPageHeader title="Error" />
        </template>

        <template #body>
          <UError
            :error="error"
            :clear="false"
            class="min-h-0 flex-1 bg-default"
          >
            <template #links>
              <UButton
                v-for="link in links"
                :key="link.label"
                v-bind="link"
              />
            </template>
          </UError>
        </template>
      </UDashboardPanel>
    </NuxtLayout>

    <UError
      v-else
      :error="error"
    />
  </UApp>
</template>
