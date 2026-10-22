<script setup lang="ts">
useSeoMeta({ title: 'Accept invitation' })

const route = useRoute()
const { call, notifyError } = useApi()
const { acceptInvitation } = useInvitations()

onMounted(async () => {
  const { token } = route.query
  if (typeof token !== 'string') {
    notifyError('Invitation link is invalid or has expired')
    await navigateTo('/dashboard', { replace: true })
    return
  }
  const { ok, data } = await call(() => acceptInvitation(token), { successTitle: 'Invitation accepted' })
  await navigateTo(ok ? `/projects/${data.id}` : '/dashboard', { replace: true })
})
</script>

<template>
  <UContainer class="flex justify-center py-16 sm:py-24">
    <UPageCard
      title="Accepting your invitation"
      description="You'll be taken to the project in a moment."
      icon="i-lucide-loader-circle"
      :ui="{ leadingIcon: 'animate-spin' }"
      class="w-full max-w-md"
    />
  </UContainer>
</template>
