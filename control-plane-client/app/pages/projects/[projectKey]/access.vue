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
  { accessorKey: 'name', header: 'Role' },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { accessorKey: 'policies', header: 'Policies', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  ...(roles.value?.some(canEdit) ? [{ id: 'actions', meta: { class: { td: 'text-end' } } }] : [])
])

const policyColumns: TableColumn<Policy>[] = [
  { accessorKey: 'name', header: 'Policy' },
  { accessorKey: 'description', header: 'Description', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'roles', header: 'Used by', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } },
  { id: 'actions', meta: { class: { td: 'text-end' } } }
]

function isBuiltIn(item: Role | Policy) {
  return item.project_id === null
}

function canEdit(item: Role | Policy) {
  return isOwner.value && !isBuiltIn(item)
}

const rolesByPolicy = computed(() => {
  const map = new Map<Policy['id'], Role[]>()
  for (const role of roles.value ?? []) {
    for (const { id } of role.policies) {
      map.set(id, [...(map.get(id) ?? []), role])
    }
  }
  return map
})

function policyRoles(policy: Policy) {
  return rolesByPolicy.value.get(policy.id) ?? []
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
  roleModal.open({ projectKey: project.key, policies: policies.value ?? [], role, readonly: !!role && !canEdit(role) })
}

function openPolicyModal(policy?: Policy) {
  policyModal.open({ projectKey: project.key, policy, roles: policy ? policyRoles(policy) : [], readonly: !!policy && !canEdit(policy) })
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
      />
    </template>

    <template #body>
      <UTabs
        v-model="tab"
        :items="tabs"
        variant="link"
        :ui="{ leadingIcon: 'max-sm:hidden' }"
      >
        <template #roles>
          <PanelSection
            title="Roles"
            description="Members get what their roles' policies allow."
            flush
            scroll
          >
            <template #actions>
              <UButton
                v-if="isOwner"
                label="New role"
                icon="i-lucide-plus"
                color="neutral"
                variant="outline"
                size="sm"
                @click="openRoleModal()"
              />
              <p
                v-else
                class="text-xs text-muted"
              >
                Only owners can change roles.
              </p>
            </template>

            <UTable
              :data="roles"
              :columns="roleColumns"
              @select="(_, row) => openRoleModal(row.original)"
            >
              <template #name-cell="{ row }">
                <div class="flex items-center gap-2">
                  <p class="font-semibold text-highlighted">
                    {{ roleLabel(row.original.name) }}
                  </p>
                  <UBadge
                    v-if="isBuiltIn(row.original)"
                    label="Built-in"
                    variant="outline"
                  />
                </div>
              </template>

              <template #description-cell="{ row }">
                <p
                  v-if="row.original.description"
                  :title="row.original.description"
                  class="max-w-xs truncate text-muted"
                >
                  {{ row.original.description }}
                </p>
                <span
                  v-else
                  class="text-muted"
                >—</span>
              </template>

              <template #policies-cell="{ row }">
                <BadgeSummary
                  v-if="row.original.policies.length"
                  :items="row.original.policies.map(policy => ({ key: policy.id, label: policy.name }))"
                />
                <span
                  v-else
                  class="text-muted"
                >—</span>
              </template>

              <template #actions-cell="{ row }">
                <UDropdownMenu
                  v-if="canEdit(row.original)"
                  :items="roleActions(row.original)"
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
          </PanelSection>
        </template>

        <template #policies>
          <PanelSection
            title="Policies"
            description="Each policy allows or denies actions on resources."
            flush
            scroll
          >
            <template #actions>
              <UButton
                v-if="isOwner"
                label="New policy"
                icon="i-lucide-plus"
                color="neutral"
                variant="outline"
                size="sm"
                @click="openPolicyModal()"
              />
              <p
                v-else
                class="text-xs text-muted"
              >
                Only owners can change policies.
              </p>
            </template>

            <UTable
              :data="policies"
              :columns="policyColumns"
              @select="(_, row) => openPolicyModal(row.original)"
            >
              <template #name-cell="{ row }">
                <div class="flex items-center gap-2">
                  <p class="font-semibold text-highlighted">
                    {{ row.original.name }}
                  </p>
                  <UBadge
                    v-if="isBuiltIn(row.original)"
                    label="Built-in"
                    variant="outline"
                  />
                </div>
              </template>

              <template #description-cell="{ row }">
                <p
                  v-if="row.original.description"
                  :title="row.original.description"
                  class="max-w-xs truncate text-muted"
                >
                  {{ row.original.description }}
                </p>
                <span
                  v-else
                  class="text-muted"
                >—</span>
              </template>

              <template #roles-cell="{ row }">
                <BadgeSummary
                  v-if="policyRoles(row.original).length"
                  :items="policyRoles(row.original).map(role => ({ key: role.id, label: roleLabel(role.name) }))"
                />
                <span
                  v-else
                  class="text-muted"
                >—</span>
              </template>

              <template #actions-cell="{ row }">
                <UDropdownMenu
                  :items="policyActions(row.original)"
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
          </PanelSection>
        </template>
      </UTabs>
    </template>
  </UDashboardPanel>
</template>
