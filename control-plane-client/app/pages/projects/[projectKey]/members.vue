<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyConfirmModal, LazyInvitationModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Members · ${project.name}` })

const { notifySuccess, notifyFailure } = useNotify()
const { invitationsQuery, revokeInvitation } = useInvitations()
const { user } = useUserSession()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const invitationModal = overlay.create(LazyInvitationModal)
const confirmModal = overlay.create(LazyConfirmModal)

const role = computed(() => access.role(project.id))
const canInvite = access.can(project.id, 'member:invite')

const { data: invitations, isPending, refresh } = useQuery({ ...invitationsQuery(project.key), enabled: canInvite })
if (canInvite && isPending.value) {
  const { error } = await refresh()
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the invitations', fatal: true })
  }
}

const { mutate: revoke } = useMutation({
  mutation: (invitation: Invitation) => revokeInvitation(project.key, invitation.id),
  onSuccess: () => {
    notifySuccess('Invitation revoked')
    return queryCache.invalidateQueries({ key: invitationsKey(project.key) })
  },
  onError: notifyFailure
})

const columns: TableColumn<Invitation>[] = [
  { accessorKey: 'email', header: 'Email' },
  { accessorKey: 'role', header: 'Role' },
  { accessorKey: 'invited_by', header: 'Invited by', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'expires_at', header: 'Expires' },
  { id: 'actions', meta: { class: { td: 'text-end' } } }
]

function isExpired(invitation: Invitation) {
  return new Date(invitation.expires_at).getTime() < Date.now()
}

function invitationActions(invitation: Invitation): DropdownMenuItem[] {
  return [
    { label: 'Resend', icon: 'i-lucide-send', onSelect: () => openInvitationModal(invitation) },
    { label: 'Revoke', icon: 'i-lucide-ban', color: 'error', onSelect: () => confirmRevokeInvitation(invitation) }
  ]
}

function openInvitationModal(invitation?: Invitation) {
  invitationModal.open({ projectKey: project.key, invitation })
}

async function confirmRevokeInvitation(invitation: Invitation) {
  const confirmed = await confirmModal.open({
    title: `Revoke the invitation for ${invitation.email}?`,
    description: 'The link in the email stops working.',
    confirmLabel: 'Revoke'
  })
  if (confirmed) {
    revoke(invitation)
  }
}
</script>

<template>
  <div class="flex flex-1 flex-col gap-8">
    <UPageHeader
      title="Members"
      :description="`People with access to ${project.name}.`"
    >
      <template #links>
        <UButton
          v-if="canInvite"
          label="Invite member"
          icon="i-lucide-user-plus"
          @click="openInvitationModal()"
        />
      </template>
    </UPageHeader>

    <section class="border border-default">
      <div class="border-b border-default bg-muted/40 px-4 py-2.5">
        <h2 class="font-mono text-[11px] text-muted">
          You
        </h2>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-4 px-4 py-3">
        <UUser
          v-if="user"
          :name="user.name"
          :description="user.email"
          :avatar="{ src: user.image, alt: user.name }"
        />
        <div
          v-if="role"
          class="flex items-center gap-3"
        >
          <span class="text-sm text-muted max-sm:hidden">{{ roleDetails[role].description }}</span>
          <UBadge :label="roleDetails[role].label" />
        </div>
      </div>
    </section>

    <section
      v-if="canInvite"
      class="flex flex-col gap-3"
    >
      <h2 class="text-base font-semibold text-highlighted">
        Pending invitations
      </h2>

      <UTable
        v-if="invitations?.length"
        :data="invitations"
        :columns="columns"
      >
        <template #email-cell="{ row }">
          <span class="font-medium text-highlighted">{{ row.original.email }}</span>
        </template>

        <template #role-cell="{ row }">
          <UBadge :label="roleDetails[row.original.role].label" />
        </template>

        <template #expires_at-cell="{ row }">
          <UBadge
            v-if="isExpired(row.original)"
            label="Expired"
            color="error"
          />
          <NuxtTime
            v-else
            :datetime="row.original.expires_at"
            relative
            class="text-muted"
          />
        </template>

        <template #actions-cell="{ row }">
          <UDropdownMenu
            :items="invitationActions(row.original)"
            :content="{ align: 'end' }"
          >
            <UButton
              icon="i-lucide-ellipsis-vertical"
              :aria-label="`Actions for ${row.original.email}`"
              color="neutral"
              variant="ghost"
            />
          </UDropdownMenu>
        </template>
      </UTable>

      <UEmpty
        v-else
        icon="i-lucide-mail"
        title="No pending invitations"
        description="Invite people by email. The link works for 7 days."
        :actions="[{ label: 'Invite member', icon: 'i-lucide-user-plus', onClick: () => openInvitationModal() }]"
      />
    </section>

    <p
      v-else
      class="text-sm text-muted"
    >
      You don't have permission to invite people to this project.
    </p>

    <div class="flex flex-col items-center gap-2 border border-dashed border-accented px-6 py-10 text-center">
      <UBadge
        label="Coming soon"
        variant="outline"
      />
      <p class="mt-2 font-semibold text-highlighted">
        Member list
      </p>
      <p class="max-w-md text-sm text-muted">
        Beacon doesn't list a project's members yet. People who accept an invitation get their role right away.
      </p>
    </div>
  </div>
</template>
