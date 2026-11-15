<script setup lang="ts">
import type { ButtonProps } from '@nuxt/ui'

useSeoMeta({ title: 'Accept invitation' })
definePageMeta({
  layout: 'dashboard',
  key: route => route.fullPath
})

const route = useRoute()
const { user, clear } = useUserSession()
const { notifySuccess } = useNotify()
const { acceptOrganizationInvitation } = useOrganizationInvitations()
const queryCache = useQueryCache()
const token = typeof route.query.token === 'string' ? route.query.token : undefined

const goToProjects: ButtonProps = { label: 'Go to projects', color: 'neutral', variant: 'link', to: '/dashboard' }
const switchAccountAction: ButtonProps = { label: 'Switch account', variant: 'link', onClick: switchAccount }
const retryAction: ButtonProps = { label: 'Try again', variant: 'link', onClick: accept }

const { mutate, error } = useMutation({
  mutation: acceptOrganizationInvitation,
  onSuccess: async (organization) => {
    notifySuccess(`You joined ${organization.name}`)
    await Promise.all([
      queryCache.invalidateQueries({ key: organizationsKey }),
      queryCache.invalidateQueries({ key: projectsKey })
    ])
    await navigateTo(`/organizations/${organization.key}`, { replace: true })
  }
})

const failureContent = computed(() => {
  if (!token) {
    return { title: 'This invitation link is incomplete', description: 'Open the link from the email again, or ask for a new invitation.', actions: [goToProjects] }
  }
  if (!error.value) {
    return undefined
  }
  if (isAlreadyMember(error.value)) {
    return { title: 'You\'re already a member of this organization', description: 'Find it in the organization switcher.', actions: [goToProjects] }
  }
  switch (error.value.status) {
    case 403:
      return { title: 'This invitation is for another email address', description: `You're signed in as ${user.value?.email}. Sign in with the invited email to accept it.`, actions: [switchAccountAction, goToProjects] }
    case 404:
      return { title: 'This invitation is no longer valid', description: 'It may have expired, been revoked or already been used. Ask for a new one.', actions: [goToProjects] }
    default:
      return { title: 'We couldn\'t accept the invitation', description: error.value.data?.message, actions: [retryAction, goToProjects] }
  }
})

function accept() {
  if (token) {
    mutate(token)
  }
}

async function switchAccount() {
  await clear()
  await navigateTo({ path: route.path, query: route.query, force: true })
}

onMounted(accept)
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader title="Accept invitation" />
    </template>

    <template #body>
      <UEmpty
        v-if="failureContent"
        :title="failureContent.title"
        :description="failureContent.description"
        :actions="failureContent.actions"
      />

      <UEmpty
        v-else
        title="Joining the organization"
        description="Checking your invitation…"
        role="status"
      >
        <template #leading>
          <BeaconPulse />
        </template>
      </UEmpty>
    </template>
  </UDashboardPanel>
</template>
