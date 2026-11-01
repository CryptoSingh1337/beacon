<script setup lang="ts">
useSeoMeta({ title: 'Verify email' })
definePageMeta({
  layout: 'auth',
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
  <UPageCard
    title="Verifying your email"
    description="You'll be taken to the login page in a moment."
    icon="i-lucide-loader-circle"
    :ui="{ container: 'p-6 sm:p-8', leadingIcon: 'animate-spin' }"
    class="w-full"
  />
</template>
