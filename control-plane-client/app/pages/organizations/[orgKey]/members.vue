<script setup lang="ts">
import type { DropdownMenuItem, TableColumn, TabsItem } from '@nuxt/ui'
import { LazyConfirmModal, LazyOrganizationInvitationModal, LazyOrganizationMemberRoleModal } from '#components'

const { organization } = defineProps<{
  organization: OrganizationWithRole
}>()

useSeoMeta({ title: () => `Members & invitations · ${organization.name}` })

const tabs = [
  { label: 'Members', icon: 'i-lucide-users', value: 'members', slot: 'members' as const },
  { label: 'Invitations', icon: 'i-lucide-mail', value: 'invitations', slot: 'invitations' as const }
] satisfies TabsItem[]

const route = useRoute()
const router = useRouter()
const tab = computed({
  get: () => tabs.find(candidate => candidate.value === route.query.tab)?.value ?? 'members',
  set: (value: string | number) => router.replace({ query: { tab: String(value) } })
})

const { notifySuccess, notifyFailure } = useNotify()
const { organizationMembersQuery, removeOrganizationMember, leaveOrganization } = useOrganizationMembers()
const { organizationInvitationsQuery, revokeOrganizationInvitation } = useOrganizationInvitations()
const { user } = useUserSession()
const queryCache = useQueryCache()
const overlay = useOverlay()
const invitationModal = overlay.create(LazyOrganizationInvitationModal)
const memberRoleModal = overlay.create(LazyOrganizationMemberRoleModal)
const confirmModal = overlay.create(LazyConfirmModal)

const isOwner = computed(() => organization.role === 'OWNER')
const canManage = computed(() => organizationCan(organization, 'organization_member:manage'))

const { data: memberPages, isPending: membersPending, isLoading: membersLoading, refresh: refreshMembers, hasNextPage: hasMoreMembers, loadNextPage: loadMoreMembers } = useInfiniteQuery(organizationMembersQuery(organization.key))
const { data: invitationPages, isPending: invitationsPending, isLoading: invitationsLoading, refresh: refreshInvitations, hasNextPage: hasMoreInvitations, loadNextPage: loadMoreInvitations } = useInfiniteQuery({ ...organizationInvitationsQuery(organization.key), enabled: canManage })
const members = computed(() => memberPages.value?.pages.flatMap(page => page.items))
const invitations = computed(() => invitationPages.value?.pages.flatMap(page => page.items))
if (membersPending.value || (canManage.value && invitationsPending.value)) {
  const [membersState, invitationsState] = await Promise.all([refreshMembers(), canManage.value ? refreshInvitations() : undefined])
  const error = membersState.error ?? invitationsState?.error
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the members', fatal: true })
  }
}

const { mutate: remove } = useMutation({
  mutation: (member: OrganizationMember) => isYou(member) ? leaveOrganization(organization.key) : removeOrganizationMember(organization.key, member.user_id),
  onSuccess: async (_, member) => {
    if (isYou(member)) {
      notifySuccess(`You left ${organization.name}`)
      await Promise.all([
        queryCache.invalidateQueries({ key: organizationsKey }),
        queryCache.invalidateQueries({ key: projectsKey })
      ])
      await navigateTo('/dashboard')
    } else {
      notifySuccess('Member removed')
      await queryCache.invalidateQueries({ key: organizationMembersKey(organization.key) })
    }
  },
  onError: notifyFailure
})

const { mutate: revoke } = useMutation({
  mutation: (invitation: OrganizationInvitation) => revokeOrganizationInvitation(organization.key, invitation.id),
  onSuccess: () => {
    notifySuccess('Invitation revoked')
    return queryCache.invalidateQueries({ key: organizationInvitationsKey(organization.key) })
  },
  onError: notifyFailure
})

const memberColumns = computed<TableColumn<OrganizationMember>[]>(() => [
  { accessorKey: 'name', header: 'Member' },
  { accessorKey: 'role', header: 'Role' },
  { accessorKey: 'joined_at', header: 'Joined', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(members.value?.some(member => memberActions(member).length) ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

const invitationColumns: TableColumn<OrganizationInvitation>[] = [
  { accessorKey: 'email', header: 'Email' },
  { accessorKey: 'role', header: 'Role' },
  { accessorKey: 'invited_by', header: 'Invited by', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'expires_at', header: 'Expires' },
  { id: 'actions', meta: { class: { td: 'text-end' } } }
]

function isYou(member: OrganizationMember) {
  return member.user_id === user.value?.id
}

function canChangeMember(member: OrganizationMember) {
  return canManage.value && (isOwner.value || member.role !== 'OWNER')
}

function memberActions(member: OrganizationMember): DropdownMenuItem[] {
  return [
    ...(canChangeMember(member)
      ? [{ label: 'Change role', icon: 'i-lucide-user-cog', onSelect: () => memberRoleModal.open({ organization, member }) }]
      : []),
    ...(isYou(member) || canChangeMember(member)
      ? [{
          label: isYou(member) ? 'Leave organization' : 'Remove',
          icon: isYou(member) ? 'i-lucide-log-out' : 'i-lucide-user-minus',
          color: 'error' as const,
          onSelect: () => confirmRemoveMember(member)
        }]
      : [])
  ]
}

function invitationActions(invitation: OrganizationInvitation): DropdownMenuItem[] {
  return [
    ...(invitation.role !== 'OWNER' || isOwner.value ? [{ label: 'Resend', icon: 'i-lucide-send', onSelect: () => openInvitationModal(invitation) }] : []),
    { label: 'Revoke', icon: 'i-lucide-ban', color: 'error', onSelect: () => confirmRevokeInvitation(invitation) }
  ]
}

function openInvitationModal(invitation?: OrganizationInvitation) {
  invitationModal.open({ organization, invitation })
}

async function confirmRemoveMember(member: OrganizationMember) {
  const confirmed = await confirmModal.open(isYou(member)
    ? {
        title: `Leave ${organization.name}?`,
        description: 'You lose access to it and all of its projects right away. Someone has to invite you again.',
        confirmLabel: 'Leave organization'
      }
    : {
        title: `Remove ${member.name}?`,
        description: `They lose access to ${organization.name} and all of its projects.`,
        confirmLabel: 'Remove member'
      })
  if (confirmed) {
    remove(member)
  }
}

async function confirmRevokeInvitation(invitation: OrganizationInvitation) {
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
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Members & invitations"
        :description="`People in ${organization.name}, and invitations to join it.`"
      >
        <template #links>
          <UButton
            v-if="canManage && (tab === 'members' || invitations?.length)"
            label="Invite member"
            icon="i-lucide-user-plus"
            @click="openInvitationModal()"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <UTabs
        v-model="tab"
        :items="tabs"
        variant="link"
        :ui="{ leadingIcon: 'max-sm:hidden' }"
      >
        <template #members>
          <PanelSection
            title="Members"
            :description="`People in ${organization.name}.`"
            flush
            scroll
          >
            <UTable
              :data="members"
              :columns="memberColumns"
            >
              <template #name-cell="{ row }">
                <UUser
                  :name="row.original.name"
                  :description="row.original.email"
                  :avatar="{ src: row.original.image, alt: row.original.name }"
                  :chip="isYou(row.original)"
                />
              </template>

              <template #role-cell="{ row }">
                <UBadge :label="organizationRoleLabel(row.original.role)" />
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
                  v-if="memberActions(row.original).length"
                  :items="memberActions(row.original)"
                  :content="{ align: 'end' }"
                >
                  <UButton
                    icon="i-lucide-ellipsis"
                    :aria-label="`Actions for ${row.original.name}`"
                    color="neutral"
                    variant="ghost"
                    size="sm"
                  />
                </UDropdownMenu>
              </template>
            </UTable>

            <ListMore
              :has-next-page="hasMoreMembers"
              :loading="membersLoading"
              @load="loadMoreMembers()"
            />
          </PanelSection>
        </template>

        <template #invitations>
          <PanelSection
            title="Pending invitations"
            description="Each emailed link works for 7 days."
            flush
            scroll
            :fill="!canManage || !invitations?.length"
          >
            <template v-if="canManage">
              <UTable
                v-if="invitations?.length"
                :data="invitations"
                :columns="invitationColumns"
              >
                <template #email-cell="{ row }">
                  <span class="font-semibold text-highlighted">{{ row.original.email }}</span>
                </template>

                <template #role-cell="{ row }">
                  <UBadge :label="organizationRoleLabel(row.original.role)" />
                </template>

                <template #expires_at-cell="{ row }">
                  <UBadge
                    v-if="isExpired(row.original.expires_at)"
                    label="Expired"
                    color="error"
                    class="before:size-1.5 before:shrink-0 before:rounded-full before:bg-current"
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
                      icon="i-lucide-ellipsis"
                      :aria-label="`Actions for ${row.original.email}`"
                      color="neutral"
                      variant="ghost"
                      size="sm"
                    />
                  </UDropdownMenu>
                </template>
              </UTable>

              <UEmpty
                v-else
                title="No pending invitations"
                description="Invite people by email. The link works for 7 days."
                :actions="[{ label: 'Invite member', variant: 'link', onClick: () => openInvitationModal() }]"
              />

              <ListMore
                :has-next-page="hasMoreInvitations"
                :loading="invitationsLoading"
                @load="loadMoreInvitations()"
              />
            </template>

            <UEmpty
              v-else
              title="You can't see invitations"
              description="Only owners and admins of this organization see them."
            />
          </PanelSection>
        </template>
      </UTabs>
    </template>
  </UDashboardPanel>
</template>
