<script setup lang="ts">
import type { DropdownMenuItem, TableColumn, TabsItem } from '@nuxt/ui'
import type { BadgeSummaryItem } from '~/components/BadgeSummary.vue'
import { LazyConfirmModal, LazyInvitationModal, LazyMemberDetailsModal, LazyMemberPolicyModal, LazyMemberRoleModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Members & invitations · ${project.name}` })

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

const { notifySuccess, notifyError, notifyFailure } = useNotify()
const { membersQuery, removeMember, removeMemberPolicy, leaveProject } = useMembers()
const { invitationsQuery, revokeInvitation } = useInvitations()
const { environmentsQuery } = useEnvironments()
const { user } = useUserSession()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const invitationModal = overlay.create(LazyInvitationModal)
const memberDetailsModal = overlay.create(LazyMemberDetailsModal)
const memberRoleModal = overlay.create(LazyMemberRoleModal)
const memberPolicyModal = overlay.create(LazyMemberPolicyModal)
const confirmModal = overlay.create(LazyConfirmModal)

const isOwner = computed(() => access.owner(project.id))
const canInvite = computed(() => access.can(project, 'member:invite'))
const canRemove = computed(() => access.can(project, 'member:remove'))

const { data: memberPages, isPending: membersPending, isLoading: membersLoading, refresh: refreshMembers, hasNextPage: hasMoreMembers, loadNextPage: loadMoreMembers } = useInfiniteQuery(membersQuery(project.key))
const { data: invitationPages, isPending: invitationsPending, isLoading: invitationsLoading, refresh: refreshInvitations, hasNextPage: hasMoreInvitations, loadNextPage: loadMoreInvitations } = useInfiniteQuery({ ...invitationsQuery(project.key), enabled: canInvite })
const members = computed(() => memberPages.value?.pages.flatMap(page => page.items))
const invitations = computed(() => invitationPages.value?.pages.flatMap(page => page.items))
const { data: environments } = useQuery(environmentsQuery(project.key))
if (membersPending.value || (canInvite.value && invitationsPending.value)) {
  const [membersState, invitationsState] = await Promise.all([refreshMembers(), canInvite.value ? refreshInvitations() : undefined])
  const error = membersState.error ?? invitationsState?.error
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the members', fatal: true })
  }
}

const { mutate: remove } = useMutation({
  mutation: (member: Member) => isYou(member) ? leaveProject(project.key) : removeMember(project.key, member.user_id),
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

const { mutate: removePolicy } = useMutation({
  mutation: (member: Member) => removeMemberPolicy(project.key, member.user_id, { version: member.version }),
  onSuccess: async () => {
    notifySuccess('Inline policy removed')
    await Promise.all([
      queryCache.invalidateQueries({ key: membersKey(project.key) }),
      queryCache.invalidateQueries({ key: projectAccessKey })
    ])
  },
  onError: (error, member) => {
    if (isVersionConflict(error)) {
      notifyError(`${member.name} changed since you opened this page. The list now shows the latest inline policy.`)
    } else {
      notifyFailure(error)
    }
    return queryCache.invalidateQueries({ key: membersKey(project.key) })
  }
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
  { accessorKey: 'name', header: 'Member' },
  { accessorKey: 'roles', header: 'Roles' },
  { accessorKey: 'policy', header: 'Inline policy', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'joined_at', header: 'Joined', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(members.value?.some(member => memberActions(member).length) ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

const invitationColumns: TableColumn<Invitation>[] = [
  { accessorKey: 'email', header: 'Email' },
  { accessorKey: 'role', header: 'Role' },
  { accessorKey: 'invited_by', header: 'Invited by', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'expires_at', header: 'Expires' },
  { id: 'actions', meta: { class: { td: 'text-end' } } }
]

function isMemberOwner(member: Member) {
  return member.roles.some(role => role.name === 'OWNER')
}

function isYou(member: Member) {
  return member.user_id === user.value?.id
}

function canRemoveMember(member: Member) {
  return isYou(member) || (canRemove.value && (isOwner.value || !isMemberOwner(member)))
}

function roleBadges(member: Member): BadgeSummaryItem[] {
  return member.roles.map(role => ({ key: role.id, label: roleLabel(role.name) }))
}

function statementBadges(member: Member): BadgeSummaryItem[] {
  return (member.policy?.statements ?? [])
    .map((statement, index) => ({
      key: index,
      label: `${statement.actions.join(', ')} · ${statement.resources.map(resource => resourceLabel(resource, environments.value ?? [])).join(', ')}`,
      color: statement.effect === 'ALLOW' ? 'success' as const : 'error' as const,
      icon: statement.effect === 'ALLOW' ? 'i-lucide-plus' : 'i-lucide-minus',
      hint: statement.effect === 'ALLOW' ? 'Allow' : 'Deny'
    }))
    .toSorted((a, b) => Number(b.hint === 'Deny') - Number(a.hint === 'Deny'))
}

async function openMember(member: Member) {
  const action = await memberDetailsModal.open({ projectKey: project.key, member, canEdit: isOwner.value })
  if (action === 'roles') {
    memberRoleModal.open({ projectKey: project.key, member })
  } else if (action === 'policy') {
    memberPolicyModal.open({ projectKey: project.key, member })
  }
}

function memberActions(member: Member): DropdownMenuItem[] {
  return [
    ...(isOwner.value
      ? [
          { label: 'Change roles', icon: 'i-lucide-user-cog', onSelect: () => memberRoleModal.open({ projectKey: project.key, member }) },
          { label: member.policy ? 'Edit inline policy' : 'Add inline policy', icon: 'i-lucide-shield', onSelect: () => memberPolicyModal.open({ projectKey: project.key, member }) },
          ...(member.policy ? [{ label: 'Remove inline policy', icon: 'i-lucide-shield-off', color: 'error' as const, onSelect: () => confirmRemovePolicy(member) }] : [])
        ]
      : []),
    ...(canRemoveMember(member)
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
    ...(invitation.role !== 'OWNER' || isOwner.value ? [{ label: 'Resend', icon: 'i-lucide-send', onSelect: () => openInvitationModal(invitation) }] : []),
    { label: 'Revoke', icon: 'i-lucide-ban', color: 'error', onSelect: () => confirmRevokeInvitation(invitation) }
  ]
}

function openInvitationModal(invitation?: Invitation) {
  invitationModal.open({ project, invitation })
}

async function confirmRemovePolicy(member: Member) {
  const confirmed = await confirmModal.open({
    title: `Remove ${member.name}'s inline policy?`,
    description: 'They keep only what their roles allow.',
    confirmLabel: 'Remove inline policy'
  })
  if (confirmed) {
    removePolicy(member)
  }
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
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Members & invitations"
        :description="`People with access to ${project.name}, and invitations to join it.`"
      >
        <template #links>
          <UButton
            v-if="canInvite && (tab === 'members' || invitations?.length)"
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
            :description="`People with access to ${project.name}.`"
            scroll
          >
            <UTable
              :data="members"
              :columns="memberColumns"
              @select="(_, row) => openMember(row.original)"
            >
              <template #name-cell="{ row }">
                <div class="flex items-center gap-3">
                  <UUser
                    :name="row.original.name"
                    :description="row.original.email"
                    :avatar="{ src: row.original.image, alt: row.original.name }"
                    :chip="isYou(row.original)"
                  />
                </div>
              </template>

              <template #roles-cell="{ row }">
                <BadgeSummary :items="roleBadges(row.original)" />
              </template>

              <template #policy-cell="{ row }">
                <BadgeSummary
                  v-if="row.original.policy?.statements.length"
                  :items="statementBadges(row.original)"
                  mono
                />
                <span
                  v-else
                  class="text-muted"
                >—</span>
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
            scroll
            :fill="!canInvite || !invitations?.length"
          >
            <template v-if="canInvite">
              <UTable
                v-if="invitations?.length"
                :data="invitations"
                :columns="invitationColumns"
              >
                <template #email-cell="{ row }">
                  <span class="font-semibold text-highlighted">{{ row.original.email }}</span>
                </template>

                <template #role-cell="{ row }">
                  <UBadge :label="roleLabel(row.original.role)" />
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
              description="Only people who can invite members to this project see them."
            />
          </PanelSection>
        </template>
      </UTabs>
    </template>
  </UDashboardPanel>
</template>
