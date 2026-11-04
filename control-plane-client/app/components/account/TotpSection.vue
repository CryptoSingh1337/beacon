<script setup lang="ts">
import { LazyAccountTotpDisableModal, LazyAccountTotpSetupModal } from '#components'

const { totpQuery } = useTotp()
const overlay = useOverlay()
const setupModal = overlay.create(LazyAccountTotpSetupModal)
const disableModal = overlay.create(LazyAccountTotpDisableModal)
const { data: totp, error, isPending, refetch } = useQuery(totpQuery())

const recoveryCodesLeft = computed(() => {
  const left = totp.value?.recovery_codes_left ?? 0
  if (left === 0) {
    return 'No recovery codes left: turn it off and on again for new ones.'
  }
  return `${left} recovery ${left === 1 ? 'code' : 'codes'} left.`
})
</script>

<template>
  <section class="flex flex-col gap-4">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div class="min-w-0 flex-1 basis-64">
        <h3 class="flex items-center gap-2 text-sm font-semibold text-highlighted">
          Two-factor authentication
          <UBadge
            v-if="totp?.enabled"
            label="On"
            color="success"
            class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
          />
        </h3>
        <p
          v-if="totp?.enabled"
          class="text-sm text-muted"
        >
          Signing in asks for a code from your authenticator app. {{ recoveryCodesLeft }}
        </p>
        <p
          v-else
          class="text-sm text-muted"
        >
          Ask for a code from an authenticator app each time you sign in.
        </p>
      </div>

      <UButton
        v-if="totp?.enabled"
        label="Turn off"
        color="error"
        variant="subtle"
        @click="disableModal.open()"
      />
      <UButton
        v-else
        label="Turn on"
        icon="i-lucide-shield-check"
        color="neutral"
        variant="outline"
        :loading="isPending"
        :disabled="!totp"
        @click="setupModal.open()"
      />
    </div>

    <UAlert
      v-if="error"
      title="Couldn't load your two-factor authentication"
      color="error"
      variant="subtle"
      :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
    />
  </section>
</template>
