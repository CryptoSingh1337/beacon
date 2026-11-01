<script setup lang="ts">
import type { DropdownMenuItem, TableColumn, TabsItem } from '@nuxt/ui'
import { LazyConfirmModal, LazyPolicyModal, LazyRoleModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => `Access · ${project.name}` })

const tabs = [
  { label: 'Roles', icon: 'i-lucide-users-round', value: 'roles', slot: 'roles' as const },
  { label: 'Policies', icon: 'i-lucide-file-lock', value: 'policies', slot: 'policies' as const }
] satisfies TabsItem[]

const route = useRoute()
const router = useRouter()
const tab = computed({
  get: () => tabs.find(candidate => candidate.value === route.query.tab)?.value ?? 'roles',
  set: (value: string | number) => router.replace({ query: { tab: String(value) } })
})

const { notifySuccess, notifyFailure } = useNotify()
const { rolesQuery, deleteRole } = useRoles()
const { policiesQuery, deletePolicy } = usePolicies()
const access = useProjectAccess()
const queryCache = useQueryCache()
const overlay = useOverlay()
const roleModal = overlay.create(LazyRoleModal)
const policyModal = overlay.create(LazyPolicyModal)
const confirmModal = overlay.create(LazyConfirmModal)

const isOwner = computed(() => access.owner(project.id))

const { data: roles, isPending: rolesPending, refresh: refreshRoles } = useQuery(rolesQuery(project.key))
const { data: policies, isPending: policiesPending, refresh: refreshPolicies } = useQuery(policiesQuery(project.key))
if (rolesPending.value || policiesPending.value) {
  const [rolesState, policiesState] = await Promise.all([refreshRoles(), refreshPolicies()])
  const error = rolesState.error ?? policiesState.error
  if (error) {
    throw createError({ status: error.status, statusText: 'Could not load the roles and policies', fatal: true })
  }
}

const { mutate: removeRole } = useMutation({
  mutation: (role: Role) => deleteRole(project.key, role.id),
  onSuccess: () => {
    notifySuccess('Role deleted')
    return queryCache.invalidateQueries({ key: rolesKey(project.key) })
  },
  onError: notifyFailure
})

const { mutate: removePolicy } = useMutation({
  mutation: (policy: Policy) => deletePolicy(project.key, policy.id),
  onSuccess: async () => {
    notifySuccess('Policy deleted')
    await Promise.all([
      queryCache.invalidateQueries({ key: policiesKey(project.key) }),
      queryCache.invalidateQueries({ key: rolesKey(project.key) })
    ])
  },
  onError: notifyFailure
})

const roleColumns = computed<TableColumn<Role>[]>(() => [
  { accessorKey: 'name', header: 'Role', meta: { class: { td: 'whitespace-normal' } } },
  { accessorKey: 'policies', header: 'Policies', meta: { class: { th: 'max-sm:hidden', td: 'whitespace-normal max-sm:hidden' } } },
  ...(roles.value?.some(canEdit) ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

const policyColumns: TableColumn<Policy>[] = [
  { accessorKey: 'name', header: 'Policy', meta: { class: { td: 'whitespace-normal' } } },
  { id: 'roles', header: 'Used by', meta: { class: { th: 'max-sm:hidden', td: 'whitespace-normal max-sm:hidden' } } },
  { id: 'actions', meta: { class: { td: 'text-end' } } }
]

function isBuiltIn(item: Role | Policy) {
  return item.project_id === null
}

function canEdit(item: Role | Policy) {
  return isOwner.value && !isBuiltIn(item)
}

function policyRoles(policy: Policy) {
  return roles.value?.filter(role => role.policies.some(candidate => candidate.id === policy.id)) ?? []
}

function roleActions(role: Role): DropdownMenuItem[] {
  return [
    { label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openRoleModal(role) },
    { label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeleteRole(role) }
  ]
}

function policyActions(policy: Policy): DropdownMenuItem[] {
  return canEdit(policy)
    ? [
        { label: 'Edit', icon: 'i-lucide-pencil', onSelect: () => openPolicyModal(policy) },
        { label: 'Delete', icon: 'i-lucide-trash', color: 'error', onSelect: () => confirmDeletePolicy(policy) }
      ]
    : [{ label: 'View', icon: 'i-lucide-eye', onSelect: () => openPolicyModal(policy) }]
}

function openRoleModal(role?: Role) {
  roleModal.open({ projectKey: project.key, policies: policies.value ?? [], role })
}

function openPolicyModal(policy?: Policy) {
  policyModal.open({ projectKey: project.key, policy, readonly: !!policy && !canEdit(policy) })
}

async function confirmDeleteRole(role: Role) {
  const confirmed = await confirmModal.open({
    title: `Delete ${role.name}?`,
    description: 'Members and pending invitations can\'t be using it. This can\'t be undone.',
    confirmLabel: 'Delete role'
  })
  if (confirmed) {
    removeRole(role)
  }
}

async function confirmDeletePolicy(policy: Policy) {
  const confirmed = await confirmModal.open({
    title: `Delete ${policy.name}?`,
    description: 'It\'s removed from every role that holds it. This can\'t be undone.',
    confirmLabel: 'Delete policy'
  })
  if (confirmed) {
    removePolicy(policy)
  }
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        title="Access"
        description="Roles hold policies, and policies decide what members can do."
      >
        <template #links>
          <UButton
            v-if="isOwner"
            :label="tab === 'roles' ? 'New role' : 'New policy'"
            icon="i-lucide-plus"
            @click="tab === 'roles' ? openRoleModal() : openPolicyModal()"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <UTabs
        v-model="tab"
        :items="tabs"
        variant="link"
        :ui="{ leadingIcon: 'max-sm:hidden', list: 'mb-4' }"
      >
        <template #roles>
          <UTable
            :data="roles"
            :columns="roleColumns"
          >
            <template #name-cell="{ row }">
              <div class="flex flex-wrap items-center gap-2">
                <p class="font-medium text-highlighted">
                  {{ roleLabel(row.original.name) }}
                </p>
                <UBadge
                  v-if="isBuiltIn(row.original)"
                  label="Built-in"
                  variant="outline"
                />
              </div>
              <p
                v-if="row.original.description"
                class="line-clamp-2 max-w-sm text-muted"
              >
                {{ row.original.description }}
              </p>
            </template>

            <template #policies-cell="{ row }">
              <div
                v-if="row.original.policies.length"
                class="flex flex-wrap gap-1"
              >
                <UBadge
                  v-for="policy in row.original.policies"
                  :key="policy.id"
                  :label="policy.name"
                />
              </div>
              <span
                v-else
                class="text-muted"
              >None</span>
            </template>

            <template #actions-cell="{ row }">
              <UDropdownMenu
                v-if="canEdit(row.original)"
                :items="roleActions(row.original)"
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
        </template>

        <template #policies>
          <UTable
            :data="policies"
            :columns="policyColumns"
          >
            <template #name-cell="{ row }">
              <div class="flex flex-wrap items-center gap-2">
                <p class="font-medium text-highlighted">
                  {{ row.original.name }}
                </p>
                <UBadge
                  v-if="isBuiltIn(row.original)"
                  label="Built-in"
                  variant="outline"
                />
              </div>
              <p
                v-if="row.original.description"
                class="line-clamp-2 max-w-sm text-muted"
              >
                {{ row.original.description }}
              </p>
            </template>

            <template #roles-cell="{ row }">
              <div
                v-if="policyRoles(row.original).length"
                class="flex flex-wrap gap-1"
              >
                <UBadge
                  v-for="role in policyRoles(row.original)"
                  :key="role.id"
                  :label="roleLabel(role.name)"
                />
              </div>
              <span
                v-else
                class="text-muted"
              >None</span>
            </template>

            <template #actions-cell="{ row }">
              <UDropdownMenu
                :items="policyActions(row.original)"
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
        </template>
      </UTabs>

      <p
        v-if="!isOwner"
        class="text-sm text-muted"
      >
        Only owners can change roles and policies.
      </p>
    </template>
  </UDashboardPanel>
</template>
