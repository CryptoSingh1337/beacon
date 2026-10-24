<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent, TabsItem } from '@nuxt/ui'
import { LazyConfirmModal } from '#components'

useSeoMeta({ title: 'Account' })
definePageMeta({
  layout: 'dashboard'
})

const tabs = [
  { label: 'Profile', icon: 'i-lucide-user', value: 'profile', slot: 'profile' as const },
  { label: 'API keys', icon: 'i-lucide-key-round', value: 'api-keys', slot: 'api-keys' as const },
  { label: 'Password', icon: 'i-lucide-lock', value: 'password', slot: 'password' as const },
  { label: 'Sessions', icon: 'i-lucide-monitor-smartphone', value: 'sessions', slot: 'sessions' as const }
] satisfies TabsItem[]

const route = useRoute()
const router = useRouter()
const tab = computed({
  get: () => tabs.find(candidate => candidate.value === route.query.tab)?.value ?? 'profile',
  set: (value: string | number) => router.replace({ query: { tab: String(value) } })
})

const { notifySuccess, notifyFailure } = useNotify()
const { changePassword, signOutAll } = useAuth()
const { user, clear } = useUserSession()
const confirmModal = useOverlay().create(LazyConfirmModal)
const passwordFormKey = ref(0)
const submitted = ref(false)

const fields = computed<AuthFormField[]>(() => [{
  name: 'current_password',
  type: 'password',
  label: 'Current password',
  required: true,
  eagerValidation: submitted.value
}, {
  name: 'new_password',
  type: 'password',
  label: 'New password',
  help: 'At least 8 characters.',
  required: true,
  eagerValidation: submitted.value
}])

const { mutate: change, isLoading: changingPassword } = useMutation({
  mutation: changePassword,
  onSuccess: () => {
    notifySuccess('Password changed', 'Your other devices were signed out.')
    passwordFormKey.value++
    submitted.value = false
  },
  onError: notifyFailure
})

const { mutate: signOutDevices } = useMutation({
  mutation: signOutAll,
  onSuccess: async () => {
    notifySuccess('Signed out of all devices')
    await clear()
    await navigateTo('/login')
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<ChangePassword>) {
  change(event.data)
}

async function signOutEverywhere() {
  const confirmed = await confirmModal.open({
    title: 'Sign out of all devices?',
    description: 'You\'ll be signed out here too, and every device will need to sign in again.',
    confirmLabel: 'Sign out everywhere'
  })
  if (confirmed) {
    signOutDevices()
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar title="Account" />
    </template>

    <template #body>
      <div class="mx-auto flex w-full max-w-2xl flex-col gap-8">
        <UPageHeader
          title="Account"
          description="Your profile, personal API keys, password and sessions."
        />

        <UTabs
          v-if="user"
          v-model="tab"
          :items="tabs"
          variant="link"
          :ui="{ leadingIcon: 'max-sm:hidden', list: 'mb-4 lg:mb-12' }"
        >
          <template #profile>
            <UPageCard
              title="Profile"
              description="Your name and picture come from your sign-up or your Google account."
              variant="outline"
            >
              <UUser
                :name="user.name"
                :description="user.email"
                :avatar="{ src: user.image, alt: user.name }"
                size="xl"
              />

              <dl class="mt-4 grid gap-px overflow-hidden border border-default bg-(--ui-border) sm:grid-cols-2">
                <div class="bg-default p-4">
                  <dt class="font-mono text-[11px] text-muted">
                    Email
                  </dt>
                  <dd class="mt-2">
                    <UBadge
                      v-if="user.email_verified_at"
                      label="Verified"
                      icon="i-lucide-badge-check"
                      color="success"
                    />
                    <UBadge
                      v-else
                      label="Not verified"
                      icon="i-lucide-mail-warning"
                      color="warning"
                    />
                  </dd>
                </div>

                <div class="bg-default p-4">
                  <dt class="font-mono text-[11px] text-muted">
                    Member since
                  </dt>
                  <dd class="mt-2 text-sm font-medium text-highlighted">
                    <NuxtTime
                      :datetime="user.created_at"
                      month="long"
                      year="numeric"
                    />
                  </dd>
                </div>
              </dl>
            </UPageCard>
          </template>

          <template #api-keys>
            <UserApiKeys />
          </template>

          <template #password>
            <UPageCard
              title="Password"
              description="Changing it signs out your other devices."
              variant="outline"
            >
              <UAuthForm
                :key="passwordFormKey"
                :schema="changePasswordSchema"
                :fields="fields"
                :submit="{ label: 'Update password', block: false, class: 'ms-auto flex w-fit' }"
                :loading="changingPassword"
                @submit="onSubmit"
                @error="submitted = true"
              />
            </UPageCard>
          </template>

          <template #sessions>
            <UPageCard
              title="Sessions"
              description="Signs you out everywhere, including this browser."
              variant="outline"
            >
              <UButton
                label="Sign out everywhere"
                icon="i-lucide-log-out"
                color="error"
                variant="subtle"
                class="self-start"
                @click="signOutEverywhere"
              />
            </UPageCard>
          </template>
        </UTabs>
      </div>
    </template>
  </UDashboardPanel>
</template>
