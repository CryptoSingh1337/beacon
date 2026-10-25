<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui'
import { LazyConfirmModal, LazyInvitationModal, LazyMemberPermissionsModal, LazyMemberRoleModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Members · ${project.name}` })

const { notifySuccess, notifyFailure } = useNotify()
const { membersQuery, removeMember } = useMembers()
const { invitationsQuery, revokeInvitation } = useInvitations()
const { environmentsQuery } = useEnvironments()
const { user } = useUserSession()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const invitationModal = overlay.create(LazyInvitationModal)
const memberRoleModal = overlay.create(LazyMemberRoleModal)
const memberPermissionsModal = overlay.create(LazyMemberPermissionsModal)
const confirmModal = overlay.create(LazyConfirmModal)

const canInvite = computed(() => access.can(project.id, 'member:invite'))
const canUpdate = computed(() => access.can(project.id, 'member:update'))
const canRemove = computed(() => access.can(project.id, 'member:remove'))

const { data: members, isPending: membersPending, refresh: refreshMembers } = useQuery(membersQuery(project.key))
const { data: invitations, isPending: invitationsPending, refresh: refreshInvitations } = useQuery({ ...invitationsQuery(project.key), enabled: canInvite })
const { data: environments } = useQuery(environmentsQuery(project.key))
if (membersPending.value || (canInvite.value && invitationsPending.value)) {
  const [membersState, invitationsState] = await Promise.all([refreshMembers(), canInvite.value ? refreshInvitations() : undefined])
  const error = membersState.error ?? invitationsState?.error
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the members', fatal: true })
  }
}

const { mutate: remove } = useMutation({
  mutation: (member: Member) => removeMember(project.key, member.user_id),
  onSuccess: async (_, member) => {
    if (isYou(member)) {
      notifySuccess(`You left ${project.name}`)
      await navigateTo('/dashboard')
      await queryCache.invalidateQueries({ key: projectsKey })
    } else {
      notifySuccess('Member removed')
      await queryCache.invalidateQueries({ key: membersKey(project.key) })
    }
  },
  onError: notifyFailure
})

const { mutate: revoke } = useMutation({
  mutation: (invitation: Invitation) => revokeInvitation(project.key, invitation.id),
  onSuccess: () => {
    notifySuccess('Invitation revoked')
    return queryCache.invalidateQueries({ key: invitationsKey(project.key) })
  },
  onError: notifyFailure
})

const memberColumns = computed<TableColumn<Member>[]>(() => [
  { accessorKey: 'name', header: 'Member', meta: { class: { td: 'whitespace-normal' } } },
  { accessorKey: 'role', header: 'Role', meta: { class: { td: 'whitespace-normal' } } },
  { accessorKey: 'overrides', header: 'Overrides', meta: { class: { th: 'max-sm:hidden', td: 'whitespace-normal max-sm:hidden' } } },
  { accessorKey: 'joined_at', header: 'Joined', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(canUpdate.value || canRemove.value ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

const invitationColumns: TableColumn<Invitation>[] = [
  { accessorKey: 'email', header: 'Email' },
  { accessorKey: 'role', header: 'Role' },
  { accessorKey: 'invited_by', header: 'Invited by', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'expires_at', header: 'Expires' },
  { id: 'actions', meta: { class: { td: 'text-end' } } }
]

const ownerCount = computed(() => members.value?.filter(member => member.role === 'OWNER').length ?? 0)

function isYou(member: Member) {
  return member.user_id === user.value?.id
}

function isLastOwner(member: Member) {
  return member.role === 'OWNER' && ownerCount.value === 1
}

const overridePreviewCount = 3
const expandedOverrides = reactive(new Set<number>())

function environmentName(environmentId: number) {
  return environments.value?.find(environment => environment.id === environmentId)?.name
}

function memberEnvironmentRoles(member: Member) {
  return member.environments.flatMap(environment => environment.role
    ? [{ environmentId: environment.environment_id, label: `${environmentName(environment.environment_id)}: ${roleDetails[environment.role].label}` }]
    : [])
}

function memberOverrides(member: Member) {
  return [
    ...member.overrides.map(override => ({ key: `project-${override.permission_id}`, label: override.permission, effect: override.effect })),
    ...member.environments.flatMap(environment => environment.overrides.map(override => ({
      key: `${environment.environment_id}-${override.permission_id}`,
      label: `${environmentName(environment.environment_id)} · ${override.permission}`,
      effect: override.effect
    })))
  ].toSorted((a, b) => Number(b.effect === 'DENY') - Number(a.effect === 'DENY'))
}

function visibleOverrides(member: Member) {
  const overrides = memberOverrides(member)
  return expandedOverrides.has(member.user_id) ? overrides : overrides.slice(0, overridePreviewCount)
}

function toggleOverrides(member: Member) {
  if (expandedOverrides.has(member.user_id)) {
    expandedOverrides.delete(member.user_id)
  } else {
    expandedOverrides.add(member.user_id)
  }
}

function memberActions(member: Member): DropdownMenuItem[] {
  return [
    ...(canUpdate.value
      ? [
          { label: 'Change role', icon: 'i-lucide-user-cog', onSelect: () => memberRoleModal.open({ projectKey: project.key, member }) },
          { label: 'Edit permissions', icon: 'i-lucide-shield', onSelect: () => memberPermissionsModal.open({ projectKey: project.key, member }) }
        ]
      : []),
    ...(canRemove.value && !isLastOwner(member)
      ? [{
          label: isYou(member) ? 'Leave project' : 'Remove',
          icon: isYou(member) ? 'i-lucide-log-out' : 'i-lucide-user-minus',
          color: 'error' as const,
          onSelect: () => confirmRemoveMember(member)
        }]
      : [])
  ]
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

async function confirmRemoveMember(member: Member) {
  const confirmed = await confirmModal.open(isYou(member)
    ? {
        title: `Leave ${project.name}?`,
        description: 'You lose access right away. Someone has to invite you again.',
        confirmLabel: 'Leave project'
      }
    : {
        title: `Remove ${member.name}?`,
        description: `They lose access to ${project.name} and its environments.`,
        confirmLabel: 'Remove member'
      })
  if (confirmed) {
    remove(member)
  }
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
          v-if="canInvite && invitations?.length && invitations?.length > 0"
          label="Invite member"
          icon="i-lucide-user-plus"
          @click="openInvitationModal()"
        />
      </template>
    </UPageHeader>

    <UTable
      :data="members"
      :columns="memberColumns"
    >
      <template #name-cell="{ row }">
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
          <UUser
            :name="row.original.name"
            :description="row.original.email"
            :avatar="{ src: row.original.image, alt: row.original.name }"
            :chip="isYou(row.original)"
          />
        </div>
      </template>

      <template #role-cell="{ row }">
        <div class="flex flex-wrap items-center gap-1">
          <UBadge :label="roleDetails[row.original.role].label" />
          <UBadge
            v-for="environmentRole in memberEnvironmentRoles(row.original)"
            :key="environmentRole.environmentId"
            :label="environmentRole.label"
            variant="outline"
          />
        </div>
      </template>

      <template #overrides-cell="{ row }">
        <div
          v-if="memberOverrides(row.original).length"
          class="flex flex-wrap items-center gap-1"
        >
          <UBadge
            v-for="override in visibleOverrides(row.original)"
            :key="override.key"
            :color="override.effect === 'ALLOW' ? 'success' : 'error'"
            :icon="override.effect === 'ALLOW' ? 'i-lucide-plus' : 'i-lucide-minus'"
            class="font-mono"
          >
            <span class="sr-only">{{ override.effect === 'ALLOW' ? 'Allow' : 'Deny' }}</span>
            {{ override.label }}
          </UBadge>
          <UButton
            v-if="memberOverrides(row.original).length > overridePreviewCount"
            :label="expandedOverrides.has(row.original.user_id) ? 'Show less' : `+${memberOverrides(row.original).length - overridePreviewCount} more`"
            :aria-expanded="expandedOverrides.has(row.original.user_id)"
            color="neutral"
            variant="ghost"
            size="xs"
            @click="toggleOverrides(row.original)"
          />
        </div>
        <span
          v-else
          class="text-muted"
        >None</span>
      </template>

      <template #joined_at-cell="{ row }">
        <NuxtTime
          :datetime="row.original.joined_at"
          date-style="medium"
          class="text-muted"
        />
      </template>

      <template #actions-cell="{ row }">
        <UDropdownMenu
          :items="memberActions(row.original)"
          :content="{ align: 'end' }"
        >
          <UButton
            icon="i-lucide-ellipsis-vertical"
            :aria-label="`Actions for ${row.original.name}`"
            color="neutral"
            variant="ghost"
          />
        </UDropdownMenu>
      </template>
    </UTable>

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
        :columns="invitationColumns"
      >
        <template #email-cell="{ row }">
          <span class="font-medium text-highlighted">{{ row.original.email }}</span>
        </template>

        <template #role-cell="{ row }">
          <UBadge :label="roleDetails[row.original.role].label" />
        </template>

        <template #expires_at-cell="{ row }">
          <UBadge
            v-if="isExpired(row.original.expires_at)"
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
  </div>
</template>
