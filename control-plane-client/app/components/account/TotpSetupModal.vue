<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { startTotpSetup, enableTotp } = useTotp()
const { user } = useUserSession()
const queryCache = useQueryCache()
const password = reactive<Partial<TotpPassword>>({})
const code = reactive<Partial<TotpCode>>({})
const passwordSubmitted = ref(false)
const codeSubmitted = ref(false)
const setup = ref<TotpSetup>()
const recoveryCodes = ref<string[]>()
const copied = ref(false)
let copiedTimeout: ReturnType<typeof setTimeout> | undefined

const step = computed(() => {
  if (recoveryCodes.value) {
    return 'codes'
  }
  return setup.value || !user.value?.has_password ? 'scan' : 'password'
})

const descriptions = {
  password: 'Confirm your password to continue.',
  scan: 'Scan the QR code with an authenticator app such as Google Authenticator or 1Password, then enter the code it shows.',
  codes: 'Each code signs you in once if you lose your phone. Keep them somewhere safe, like a password manager.'
}

const { mutate: start, isLoading: starting } = useMutation({
  mutation: startTotpSetup,
  onSuccess: (result) => {
    setup.value = result
  },
  onError: (error) => {
    notifyFailure(error)
    if (!user.value?.has_password) {
      emit('close')
    }
  }
})

const { mutate: enable, isLoading: enabling } = useMutation({
  mutation: enableTotp,
  onSuccess: async (result) => {
    notifySuccess('Two-factor authentication turned on')
    recoveryCodes.value = result.recovery_codes
    await queryCache.invalidateQueries({ key: totpKey })
  },
  onError: notifyFailure
})

onMounted(() => {
  if (!user.value?.has_password) {
    start({})
  }
})

onBeforeUnmount(() => clearTimeout(copiedTimeout))

function onPasswordSubmit(event: FormSubmitEvent<TotpPassword>) {
  start(event.data)
}

function onCodeSubmit(event: FormSubmitEvent<TotpCode>) {
  enable(event.data)
}

async function copyCodes() {
  await navigator.clipboard.writeText(recoveryCodes.value?.join('\n') ?? '')
  copied.value = true
  clearTimeout(copiedTimeout)
  copiedTimeout = setTimeout(() => {
    copied.value = false
  }, 2000)
}
</script>

<template>
  <UModal
    :title="step === 'codes' ? 'Save your recovery codes' : 'Turn on two-factor authentication'"
    :description="descriptions[step]"
    :dismissible="step !== 'codes'"
    :close="step !== 'codes'"
    :ui="{ content: 'sm:max-w-xl' }"
  >
    <template #body>
      <UForm
        v-if="step === 'password'"
        id="totp-password-form"
        :schema="totpPasswordSchema"
        :state="password"
        class="flex flex-col gap-4"
        @submit="onPasswordSubmit"
        @error="passwordSubmitted = true"
      >
        <UFormField
          label="Password"
          name="password"
          required
          :eager-validation="passwordSubmitted"
        >
          <UInput
            v-model="password.password"
            type="password"
            autocomplete="current-password"
            class="w-full"
          />
        </UFormField>
      </UForm>

      <div
        v-else-if="step === 'scan'"
        class="flex flex-col gap-5"
      >
        <div class="flex flex-col gap-4 sm:flex-row sm:items-center">
          <img
            v-if="setup"
            :src="setup.qr_code"
            alt="QR code for your authenticator app"
            class="size-48 shrink-0 rounded-md border border-default"
          >
          <USkeleton
            v-else
            class="size-48 shrink-0"
          />

          <div class="flex min-w-0 flex-1 flex-col gap-2">
            <p class="text-sm text-muted">
              Can't scan it? Enter this key in the app instead.
            </p>
            <CopyableKey
              v-if="setup"
              :value="setup.secret"
              block
            />
            <USkeleton
              v-else
              class="h-9 w-full"
            />
          </div>
        </div>

        <UForm
          id="totp-code-form"
          :schema="totpCodeSchema"
          :state="code"
          :disabled="!setup"
          @submit="onCodeSubmit"
          @error="codeSubmitted = true"
        >
          <UFormField
            label="Code"
            name="code"
            description="The 6-digit code your app shows for Beacon."
            required
            :eager-validation="codeSubmitted"
          >
            <UInput
              v-model="code.code"
              placeholder="123456"
              autocomplete="one-time-code"
              spellcheck="false"
              :ui="{ base: 'font-mono' }"
              class="w-full"
            />
          </UFormField>
        </UForm>
      </div>

      <div
        v-else
        class="flex flex-col gap-4"
      >
        <UAlert
          title="Save these codes now. You won't be able to see them again."
          icon="i-lucide-triangle-alert"
          color="warning"
          variant="subtle"
        />

        <div class="overflow-hidden rounded-md border border-default">
          <div class="flex items-center justify-between gap-2 border-b border-default bg-muted/40 px-4 py-2.5">
            <span class="text-xs font-medium text-muted">Recovery codes</span>
            <UButton
              :label="copied ? 'Copied' : 'Copy codes'"
              :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
              color="neutral"
              variant="outline"
              size="xs"
              @click="copyCodes"
            />
          </div>
          <ul class="grid grid-cols-2 gap-x-6 gap-y-1.5 px-4 py-3 font-mono text-sm text-highlighted">
            <li
              v-for="item in recoveryCodes"
              :key="item"
            >
              {{ item }}
            </li>
          </ul>
        </div>
      </div>
    </template>

    <template #footer>
      <UButton
        v-if="step === 'codes'"
        label="Done"
        @click="emit('close')"
      />

      <template v-else>
        <UButton
          label="Cancel"
          color="neutral"
          variant="subtle"
          @click="emit('close')"
        />
        <UButton
          v-if="step === 'password'"
          type="submit"
          form="totp-password-form"
          label="Continue"
          :loading="starting"
        />
        <UButton
          v-else
          type="submit"
          form="totp-code-form"
          label="Turn on"
          :disabled="!setup"
          :loading="enabling"
        />
      </template>
    </template>
  </UModal>
</template>
