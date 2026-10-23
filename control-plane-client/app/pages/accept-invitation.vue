<script setup lang="ts">
import type { ButtonProps } from '@nuxt/ui'

useSeoMeta({ title: 'Accept invitation' })
definePageMeta({
  layout: 'dashboard'
})

const route = useRoute()
const { user, clear } = useUserSession()
const { notifySuccess } = useNotify()
const { acceptInvitation } = useInvitations()
const queryCache = useQueryCache()

const failure = ref<{ status?: number, message?: string }>()

const goToProjects: ButtonProps = { label: 'Go to projects', color: 'neutral', variant: 'subtle', to: '/dashboard' }

const failureContent = computed(() => {
  switch (failure.value?.status) {
    case 400:
      return { title: 'This invitation link is incomplete', description: 'Open the link from the email again, or ask for a new invitation.', actions: [goToProjects] }
    case 403:
      return { title: 'This invitation is for another email address', description: `You're signed in as ${user.value?.email}. Sign in with the invited email to accept it.`, actions: [{ label: 'Switch account', icon: 'i-lucide-log-out', onClick: switchAccount }, goToProjects] }
    case 404:
      return { title: 'This invitation is no longer valid', description: 'It may have expired, been revoked or already been used. Ask for a new one.', actions: [goToProjects] }
    case 409:
      return { title: 'You\'re already a member of this project', description: 'Find it in your projects.', actions: [goToProjects] }
    default:
      return { title: 'We couldn\'t accept the invitation', description: failure.value?.message, actions: [{ label: 'Try again', icon: 'i-lucide-rotate-cw', onClick: accept }, goToProjects] }
  }
})

const { mutate } = useMutation({
  mutation: acceptInvitation,
  onSuccess: async (project) => {
    notifySuccess(`You joined ${project.name}`)
    await queryCache.invalidateQueries({ key: projectsKey })
    await navigateTo(`/projects/${project.id}`, { replace: true })
  },
  onError: (error) => {
    failure.value = { status: error.status, message: error.data?.message }
  }
})

function accept() {
  const { token } = route.query
  failure.value = undefined
  if (typeof token !== 'string') {
    failure.value = { status: 400 }
    return
  }
  mutate(token)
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
      <UDashboardNavbar title="Accept invitation" />
    </template>

    <template #body>
      <UEmpty
        v-if="failure"
        icon="i-lucide-mail-x"
        :title="failureContent.title"
        :description="failureContent.description"
        :actions="failureContent.actions"
        class="flex-1"
      />

      <UEmpty
        v-else
        title="Joining the project"
        description="Checking your invitation…"
        role="status"
        class="flex-1"
      >
        <template #leading>
          <BeaconPulse />
        </template>
      </UEmpty>
    </template>
  </UDashboardPanel>
</template>
