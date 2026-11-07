<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const props = defineProps<{
  project: Project
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { createApiKey } = useApiKeys()
const { actionsQuery } = useActions()
const { environmentsQuery } = useEnvironments()
const access = useProjectAccess()
const queryCache = useQueryCache()
const { data: actions, error, refetch } = useQuery(actionsQuery())
const { data: environments } = useQuery(environmentsQuery(props.project.key))

const state = reactive<Partial<ApiKeyInput>>({
  action_ids: []
})
const submitted = ref(false)
const expiresInDays = ref(90)
const created = ref<CreatedApiKey>()

const environmentKeys = computed(() => ['*', ...(environments.value ?? []).map(environment => environment.key)])

function canGrant(action: ActionInfo) {
  if (action.resource_type === 'PROJECT') {
    return access.can(props.project, action.name)
  }
  return environmentKeys.value.every(key => access.can(props.project, action.name, key))
}

const grantableActions = computed(() => (actions.value ?? []).filter(canGrant))

const { mutate: create, isLoading } = useMutation({
  mutation: (body: ApiKeyInput) => createApiKey(props.project.key, body),
  onSuccess: async (apiKey) => {
    notifySuccess('API key created')
    created.value = apiKey
    await queryCache.invalidateQueries({ key: apiKeysKey(props.project.key) })
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<ApiKeyInput>) {
  create({ ...event.data, expires_at: expiresIn(expiresInDays.value) })
}
</script>

<template>
  <UModal
    :title="created ? 'Copy your API key' : 'New API key'"
    :description="created ? 'Store it somewhere safe, like your service\'s secrets.' : 'Give it only the actions your service needs. They can\'t be changed later.'"
    :dismissible="!created"
    :close="!created"
    :ui="{ content: 'sm:max-w-2xl' }"
  >
    <template #body>
      <div
        v-if="created"
        class="flex flex-col items-start gap-4"
      >
        <UAlert
          title="Copy this key now. You won't be able to see it again."
          icon="i-lucide-triangle-alert"
          color="warning"
          variant="subtle"
        />
        <CopyableKey
          :value="created.key"
          block
        />
        <p class="text-sm text-muted">
          Send it on each request as <code class="whitespace-nowrap font-mono text-highlighted">Authorization: Bearer &lt;key&gt;</code>.
        </p>
      </div>

      <UForm
        v-else
        id="api-key-form"
        :schema="apiKeySchema"
        :state="state"
        class="flex flex-col gap-4"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <UFormField
          label="Name"
          name="name"
          required
          :eager-validation="submitted"
        >
          <UInput
            v-model="state.name"
            placeholder="checkout-service"
            class="w-full"
          />
        </UFormField>

        <UFormField label="Expires">
          <USelect
            v-model="expiresInDays"
            :items="expiryItems"
            class="w-full"
          />
        </UFormField>

        <UFormField
          label="Actions"
          name="action_ids"
          help="Only actions you're allowed are listed."
          required
          :eager-validation="submitted"
        >
          <UAlert
            v-if="error"
            title="Couldn't load the actions"
            color="error"
            variant="subtle"
            :actions="[{ label: 'Try again', color: 'error', variant: 'outline', onClick: () => refetch() }]"
          />

          <div
            v-else-if="actions"
            class="flex flex-col gap-4"
          >
            <UCheckboxGroup
              v-for="group in groupActions(grantableActions)"
              :key="group.resource"
              v-model="state.action_ids"
              :legend="group.label"
              :items="group.actions"
              label-key="name"
              value-key="id"
              variant="table"
              :ui="{ label: 'font-mono', legend: 'text-xs font-medium text-muted' }"
            />
          </div>

          <div
            v-else
            class="flex flex-col gap-2"
          >
            <USkeleton
              v-for="index in 5"
              :key="index"
              class="h-12"
            />
          </div>
        </UFormField>
      </UForm>
    </template>

    <template #footer>
      <UButton
        v-if="created"
        label="Done"
        @click="emit('close')"
      />

      <template v-else>
        <UButton
          label="Cancel"
          color="neutral"
          variant="subtle"
          @click="emit('close')"
        />

        <UButton
          type="submit"
          form="api-key-form"
          label="Create API key"
          :disabled="!actions"
          :loading="isLoading"
        />
      </template>
    </template>
  </UModal>
</template>
