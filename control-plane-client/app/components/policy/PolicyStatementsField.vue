<script setup lang="ts">
const { projectKey, disabled = false } = defineProps<{
  projectKey: string
  disabled?: boolean
}>()

const statements = defineModel<Statement[]>({ required: true })

const { actionsQuery } = useActions()
const { environmentsQuery } = useEnvironments()
const { data: actions, error, refetch } = useQuery({ ...actionsQuery(), enabled: () => !disabled })
const { data: environments } = useQuery(environmentsQuery(projectKey))

const effectItems: { label: string, value: Effect }[] = [
  { label: 'Allow', value: 'ALLOW' },
  { label: 'Deny', value: 'DENY' }
]

function full(entries: string[]) {
  return entries.length >= maxStatementEntries
}

function actionItems(statement: Statement) {
  const capped = (value: string) => full(statement.actions) && !statement.actions.includes(value)
  return [
    [{ label: '*', value: '*', description: 'Every action', disabled: capped('*') }],
    ...groupActions(actions.value ?? []).map(group => [
      { type: 'label' as const, label: group.label },
      { label: `${group.resource}:*`, value: `${group.resource}:*`, description: `Every action in ${group.label}`, disabled: capped(`${group.resource}:*`) },
      ...group.actions.map(action => ({ label: action.name, value: action.name, description: action.description, disabled: capped(action.name) }))
    ])
  ]
}

function resourceItems(statement: Statement) {
  const projectEnvironments = environments.value ?? []
  const resources = new Set([
    'project/*',
    'project/*/environment/*',
    ...projectEnvironments.map(environment => `project/*/environment/${environment.key}`),
    ...statement.resources
  ])
  return [...resources].map(resource => ({
    label: resourceLabel(resource, projectEnvironments),
    value: resource,
    description: resource,
    disabled: full(statement.resources) && !statement.resources.includes(resource)
  }))
}

function addResource(statement: Statement, resource: string) {
  const value = resource.trim()
  if (value && !full(statement.resources) && !statement.resources.includes(value)) {
    statement.resources.push(value)
  }
}

function effectColor(effect: Effect) {
  return effect === 'ALLOW' ? 'success' : 'error'
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <UAlert
      v-if="error"
      title="Couldn't load the actions"
      color="error"
      variant="subtle"
      :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
    />

    <section
      v-for="(statement, index) in statements"
      :key="index"
      class="overflow-hidden rounded-md border border-default"
    >
      <div class="flex items-center justify-between gap-3 border-b border-default bg-muted/40 px-4 py-2.5">
        <h3 class="text-xs font-medium text-muted">
          Statement {{ index + 1 }}
        </h3>

        <UBadge
          v-if="disabled"
          :label="statement.effect === 'ALLOW' ? 'Allow' : 'Deny'"
          :color="effectColor(statement.effect)"
        />

        <div
          v-else
          class="flex items-center gap-2"
        >
          <URadioGroup
            v-model="statement.effect"
            :items="effectItems"
            :color="effectColor(statement.effect)"
            :aria-label="`Effect of statement ${index + 1}`"
            variant="table"
            orientation="horizontal"
            indicator="hidden"
            size="xs"
            :ui="{ item: 'px-3 py-1.5' }"
          />
          <UButton
            v-if="statements.length > 1"
            icon="i-lucide-trash"
            :aria-label="`Remove statement ${index + 1}`"
            color="neutral"
            variant="ghost"
            size="xs"
            @click="statements.splice(index, 1)"
          />
        </div>
      </div>

      <dl
        v-if="disabled"
        class="flex flex-col gap-3 p-4"
      >
        <div>
          <dt class="text-xs font-medium text-muted">
            Actions
          </dt>
          <dd class="mt-1.5 flex flex-wrap gap-1">
            <UBadge
              v-for="action in statement.actions"
              :key="action"
              :label="action"
              class="font-mono"
            />
          </dd>
        </div>
        <div>
          <dt class="text-xs font-medium text-muted">
            Resources
          </dt>
          <dd class="mt-1.5 flex flex-wrap gap-1">
            <UBadge
              v-for="resource in statement.resources"
              :key="resource"
              :label="resourceLabel(resource, environments ?? [])"
            />
          </dd>
        </div>
      </dl>

      <div
        v-else
        class="flex flex-col gap-4 p-4"
      >
        <UFormField
          label="Actions"
          :name="`document.statements.${index}.actions`"
          :help="`Pick up to ${maxStatementEntries}.`"
          required
        >
          <UInputMenu
            v-model="statement.actions"
            :items="actionItems(statement)"
            value-key="value"
            multiple
            open-on-click
            placeholder="Choose actions"
            :loading="!actions && !error"
            :ui="{ tagsItem: 'font-mono' }"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Resources"
          :name="`document.statements.${index}.resources`"
          :help="`Pick up to ${maxStatementEntries} resources or type patterns, such as project/*/environment/prod-*.`"
          required
        >
          <UInputMenu
            v-model="statement.resources"
            :items="resourceItems(statement)"
            value-key="value"
            :filter-fields="['label', 'value']"
            multiple
            open-on-click
            :create-item="full(statement.resources) ? false : 'always'"
            placeholder="Choose resources"
            class="w-full"
            @create="addResource(statement, $event)"
          />
        </UFormField>
      </div>
    </section>

    <UButton
      v-if="!disabled && statements.length < maxPolicyStatements"
      label="Add statement"
      icon="i-lucide-plus"
      color="neutral"
      variant="subtle"
      class="w-fit"
      @click="statements.push(newStatement())"
    />
  </div>
</template>
