<script setup lang="ts">
useSeoMeta({ title: 'Verify email' })
definePageMeta({
  auth: false
})

const route = useRoute()
const { request, notifyError } = useApi()

onMounted(async () => {
  const { token } = route.query
  if (typeof token === 'string' && isWellFormedToken(token, 'email_verification')) {
    await request('/api/auth/verify-email', {
      method: 'POST',
      body: { token },
      successTitle: 'Email verified',
      successDescription: 'You can now log in.'
    })
  } else {
    notifyError('Verification link is invalid or has expired')
  }
  await navigateTo('/login', { replace: true })
})
</script>

<template>
  <UContainer class="flex justify-center py-16 sm:py-24">
    <UPageCard
      title="Verifying your email"
      description="You'll be taken to the login page in a moment."
      icon="i-lucide-loader-circle"
      :ui="{ leadingIcon: 'animate-spin' }"
      class="w-full max-w-md"
    />
  </UContainer>
</template>
