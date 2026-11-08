<script setup lang="ts">
import type { AuthFormField, FormSubmitEvent } from '@nuxt/ui'
import { LazyAccountDeletionModal, LazyConfirmModal } from '#components'

const sections = [
  { label: 'Profile', icon: 'i-lucide-user', value: 'profile' },
  { label: 'API keys', icon: 'i-lucide-key-round', value: 'api-keys' },
  { label: 'Connected apps', icon: 'i-lucide-plug', value: 'connected-apps' },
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
const { changePassword, addPassword, signOutAll, updateProfile } = useAuth()
const { user, clear, fetch: fetchSession } = useUserSession()
const queryCache = useQueryCache()
const overlay = useOverlay()
const confirmModal = overlay.create(LazyConfirmModal)
const deletionModal = overlay.create(LazyAccountDeletionModal)
const hasPassword = computed(() => user.value?.has_password ?? false)
const passwordFormKey = ref(0)
const submitted = ref(false)

const profile = reactive<Partial<Profile>>({})
const profileSubmitted = ref(false)

watch(isOpen, (value) => {
  if (value && user.value) {
    profile.name = user.value.name
    profile.image = isInitialsPicture(user.value.image) ? '' : user.value.image
    profileSubmitted.value = false
  }
}, { immediate: true })

const { mutate: saveProfile, isLoading: savingProfile } = useMutation({
  mutation: updateProfile,
  onSuccess: () => {
    notifySuccess('Profile updated')
    return Promise.all([
      fetchSession(),
      ...keysShowingUsers.map(key => queryCache.invalidateQueries({ key }))
    ])
  },
  onError: notifyFailure
})

function onProfileSubmit(event: FormSubmitEvent<Profile>) {
  saveProfile(event.data)
}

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

const { mutate: sendPasswordLink, isLoading: sendingPasswordLink } = useMutation({
  mutation: () => addPassword(),
  onSuccess: () => {
    notifySuccess('Password link sent', `Open the link we emailed to ${user.value?.email}. Adding a password signs you out everywhere.`)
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
          <div
            v-if="current === 'profile'"
            class="flex flex-col gap-7"
          >
            <section class="flex flex-col gap-5">
              <UUser
                :name="user.name"
                :description="user.email"
                :avatar="{ src: user.image, alt: user.name }"
                size="xl"
              />

              <dl class="grid gap-4 text-sm sm:grid-cols-2">
                <div>
                  <dt class="font-medium text-default">
                    Email
                  </dt>
                  <dd class="mt-1">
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

                <div>
                  <dt class="font-medium text-default">
                    Member since
                  </dt>
                  <dd class="mt-1 text-highlighted">
                    <NuxtTime
                      :datetime="user.created_at"
                      month="long"
                      year="numeric"
                    />
                  </dd>
                </div>
              </dl>
            </section>

            <USeparator />

            <section class="flex flex-col gap-4">
              <div>
                <h3 class="text-sm font-semibold text-highlighted">
                  Name and picture
                </h3>
                <p class="text-sm text-muted">
                  How other members see you across Beacon.
                </p>
              </div>

              <UForm
                :schema="profileSchema"
                :state="profile"
                class="flex flex-col gap-4"
                @submit="onProfileSubmit"
                @error="profileSubmitted = true"
              >
                <UFormField
                  label="Name"
                  name="name"
                  required
                  :eager-validation="profileSubmitted"
                >
                  <UInput
                    v-model="profile.name"
                    autocomplete="name"
                    class="w-full"
                  />
                </UFormField>

                <UFormField
                  label="Picture URL"
                  name="image"
                  hint="Optional"
                  description="An https link to an image. Leave it empty to use your initials."
                  :eager-validation="profileSubmitted"
                >
                  <UInput
                    v-model="profile.image"
                    placeholder="https://"
                    spellcheck="false"
                    :ui="{ base: 'font-mono' }"
                    class="w-full"
                  />
                </UFormField>

                <div class="flex justify-end">
                  <UButton
                    type="submit"
                    label="Save changes"
                    :loading="savingProfile"
                  />
                </div>
              </UForm>
            </section>

            <USeparator />

            <section class="flex flex-wrap items-center justify-between gap-4">
              <div class="min-w-0 flex-1 basis-64">
                <h3 class="text-sm font-semibold text-error">
                  Delete your account
                </h3>
                <p class="text-sm text-muted">
                  It also deletes the organizations you're the only owner of. You'll be asked to type your email to confirm.
                </p>
              </div>

              <UButton
                label="Delete account"
                icon="i-lucide-trash"
                color="error"
                variant="subtle"
                @click="deletionModal.open()"
              />
            </section>
          </div>

          <UserApiKeys v-else-if="current === 'api-keys'" />

          <UserOAuthGrants v-else-if="current === 'connected-apps'" />

          <div
            v-else
            class="flex flex-col gap-7"
          >
            <section
              v-if="hasPassword"
              class="flex flex-col gap-4"
            >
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

            <section
              v-else
              class="flex flex-wrap items-center justify-between gap-4"
            >
              <div class="min-w-0 flex-1 basis-64">
                <h3 class="text-sm font-semibold text-highlighted">
                  Password
                </h3>
                <p class="text-sm text-muted">
                  You sign in with Google. We'll email you a link to add a password, so you can also sign in with your email.
                </p>
              </div>

              <UButton
                label="Add a password"
                icon="i-lucide-mail"
                color="neutral"
                variant="outline"
                :loading="sendingPasswordLink"
                @click="sendPasswordLink()"
              />
            </section>

            <USeparator />

            <AccountTotpSection />

            <USeparator />

            <section class="flex flex-wrap items-center justify-between gap-4">
              <div class="min-w-0 flex-1 basis-64">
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
                @click="signOutEverywhere"
              />
            </section>
          </div>
        </div>
      </div>
    </template>
  </UModal>
</template>
