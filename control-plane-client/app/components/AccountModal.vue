<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'
import { LazyConfirmModal } from '#components'

const sections = [
  { label: 'Profile', icon: 'i-lucide-user', value: 'profile' },
  { label: 'API keys', icon: 'i-lucide-key-round', value: 'api-keys' },
  { label: 'Security', icon: 'i-lucide-shield', value: 'security' }
]

const { section, open, close } = useAccountModal()
const current = computed(() => sections.find(candidate => candidate.value === section.value)?.value ?? 'profile')
const isOpen = computed({
  get: () => section.value !== undefined,
  set: (value) => {
    if (!value) {
      close()
    }
  }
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
  <UModal
    v-model:open="isOpen"
    title="Account"
    :ui="{ content: 'sm:h-[min(36rem,calc(100dvh-4rem))] sm:max-w-3xl' }"
  >
    <template #body>
      <div
        v-if="user"
        class="flex flex-col gap-5 md:flex-row md:gap-6"
      >
        <nav
          aria-label="Account sections"
          class="md:sticky md:top-0 md:w-40 md:shrink-0 md:self-start"
        >
          <ul class="flex gap-1 overflow-x-auto md:flex-col md:gap-px">
            <li
              v-for="item in sections"
              :key="item.value"
              class="shrink-0"
            >
              <UButton
                :label="item.label"
                :icon="item.icon"
                :active="item.value === current"
                :aria-current="item.value === current ? 'page' : undefined"
                color="neutral"
                variant="ghost"
                active-variant="soft"
                class="w-full"
                @click="open(item.value)"
              />
            </li>
          </ul>
        </nav>

        <div class="min-w-0 flex-1">
          <section
            v-if="current === 'profile'"
            class="flex flex-col gap-5"
          >
            <p class="text-sm text-muted">
              Your name and picture come from your sign-up or your Google account.
            </p>

            <UUser
              :name="user.name"
              :description="user.email"
              :avatar="{ src: user.image, alt: user.name }"
              size="xl"
            />

            <dl class="divide-y divide-default border-y border-default text-sm">
              <div class="flex min-h-10 items-center justify-between gap-4 py-2">
                <dt class="text-muted">
                  Email
                </dt>
                <dd>
                  <UBadge
                    v-if="user.email_verified_at"
                    label="Verified"
                    color="success"
                    class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
                  />
                  <UBadge
                    v-else
                    label="Not verified"
                    color="warning"
                    class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
                  />
                </dd>
              </div>

              <div class="flex min-h-10 items-center justify-between gap-4 py-2">
                <dt class="text-muted">
                  Member since
                </dt>
                <dd class="font-medium text-highlighted">
                  <NuxtTime
                    :datetime="user.created_at"
                    month="long"
                    year="numeric"
                  />
                </dd>
              </div>
            </dl>
          </section>

          <UserApiKeys v-else-if="current === 'api-keys'" />

          <div
            v-else
            class="flex flex-col gap-7"
          >
            <section class="flex flex-col gap-4">
              <div>
                <h3 class="text-sm font-semibold text-highlighted">
                  Password
                </h3>
                <p class="text-sm text-muted">
                  Changing it signs out your other devices.
                </p>
              </div>

              <UAuthForm
                :key="passwordFormKey"
                :schema="changePasswordSchema"
                :fields="fields"
                :submit="{ label: 'Update password', block: false, class: 'ms-auto flex w-fit' }"
                :loading="changingPassword"
                @submit="onSubmit"
                @error="submitted = true"
              />
            </section>

            <USeparator />

            <section class="flex flex-col gap-4">
              <div>
                <h3 class="text-sm font-semibold text-highlighted">
                  Sessions
                </h3>
                <p class="text-sm text-muted">
                  Signs you out everywhere, including this browser.
                </p>
              </div>

              <UButton
                label="Sign out everywhere"
                icon="i-lucide-log-out"
                color="error"
                variant="subtle"
                class="w-fit"
                @click="signOutEverywhere"
              />
            </section>
          </div>
        </div>
      </div>
    </template>
  </UModal>
</template>
