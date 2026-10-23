<script setup lang="ts">
useSeoMeta({ title: 'Verify email' })
definePageMeta({
  auth: false
})

const route = useRoute()
const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { verifyEmail } = useAuth()

const { mutate } = useMutation({
  mutation: verifyEmail,
  onSuccess: () => notifySuccess('Email verified', 'You can now log in.'),
  onError: notifyFailure,
  onSettled: () => navigateTo('/login', { replace: true })
})

onMounted(async () => {
  const { token } = route.query
  if (typeof token === 'string' && isWellFormedToken(token, 'email_verification')) {
    mutate(token)
  } else {
    notifyError('Verification link is invalid or has expired')
    await navigateTo('/login', { replace: true })
  }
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
