<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import { LazyConfirmDeleteModal, LazyInvitationModal } from '#components'

useSeoMeta({ title: 'Invitations' })
definePageMeta({
  layout: 'dashboard',
  validate: route => /^[1-9]\d*$/.test(String(route.params.projectId))
})

const route = useRoute()
const projectId = Number(route.params.projectId)

const { call } = useApi()
const { listInvitations, revokeInvitation } = useInvitations()
const overlay = useOverlay()
const invitationModal = overlay.create(LazyInvitationModal)
const confirmDeleteModal = overlay.create(LazyConfirmDeleteModal)

const { data: invitations, error, refresh: refreshInvitations } = await useAsyncData(`project-${projectId}-invitations`, () => listInvitations(projectId))
if (error.value) {
  const { status } = error.value
  const statusText = status === 403
    ? 'You don\'t have permission to manage this project\'s invitations'
    : status === 404 ? 'Project not found' : 'Could not load the invitations'
  throw createError({ status, statusText, fatal: true })
}

const columns: TableColumn<Invitation>[] = [
  { accessorKey: 'email', header: 'Email' },
  { accessorKey: 'role', header: 'Role' },
  { accessorKey: 'invited_by', header: 'Invited by' },
  { accessorKey: 'expires_at', header: 'Expires' },
  { id: 'actions' }
]

function isExpired(invitation: Invitation) {
  return new Date(invitation.expires_at).getTime() < Date.now()
}

async function openInvitationModal() {
  if (await invitationModal.open({ projectId })) {
    await refreshInvitations()
  }
}

async function confirmRevokeInvitation(invitation: Invitation) {
  const confirmed = await confirmDeleteModal.open({
    title: `Revoke the invitation for ${invitation.email}?`,
    description: 'The link in the email stops working.',
    confirmLabel: 'Revoke'
  })
  if (!confirmed) {
    return
  }
  const { ok } = await call(() => revokeInvitation(projectId, invitation.id), { successTitle: 'Invitation revoked' })
  if (ok) {
    await refreshInvitations()
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UDashboardNavbar title="Invitations">
        <template #leading>
          <UButton
            icon="i-lucide-arrow-left"
            aria-label="Back to project"
            color="neutral"
            variant="ghost"
            :to="`/projects/${projectId}`"
          />
        </template>

        <template #right>
          <UButton
            label="Invite member"
            icon="i-lucide-user-plus"
            @click="openInvitationModal()"
          />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <UTable
        :data="invitations"
        :columns="columns"
        empty="No pending invitations"
      >
        <template #role-cell="{ row }">
          <UBadge
            :label="row.original.role"
            color="neutral"
            variant="subtle"
          />
        </template>

        <template #expires_at-cell="{ row }">
          <UBadge
            v-if="isExpired(row.original)"
            label="Expired"
            color="error"
            variant="subtle"
          />
          <NuxtTime
            v-else
            :datetime="row.original.expires_at"
            date-style="medium"
          />
        </template>

        <template #actions-cell="{ row }">
          <UButton
            label="Revoke"
            color="error"
            variant="ghost"
            @click="confirmRevokeInvitation(row.original)"
          />
        </template>
      </UTable>
    </template>
  </UDashboardPanel>
</template>
