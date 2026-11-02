<script setup lang="ts">
import type { FormSubmitEvent } from '@nuxt/ui'

const { projectKey } = defineProps<{
  projectKey: string
}>()

const emit = defineEmits<{
  close: []
}>()

const { notifySuccess, notifyFailure } = useNotify()
const { importAttributes } = useAttributes()
const queryCache = useQueryCache()

const state = reactive({ sample: '' })
const submitted = ref(false)
const placeholder = JSON.stringify({ Rider: { city: 'MUM', age: 40, plans: ['pro'] } }, null, 2)

const { mutate: run, data: result, isLoading } = useMutation({
  mutation: (body: AttributeImportInput) => importAttributes(projectKey, body),
  onSuccess: async ({ added }) => {
    if (added.length) {
      notifySuccess(added.length === 1 ? '1 attribute imported' : `${added.length} attributes imported`)
      await queryCache.invalidateQueries({ key: attributesKey(projectKey) })
    }
  },
  onError: notifyFailure
})

function onSubmit(event: FormSubmitEvent<AttributeImportFormInput>) {
  run(event.data)
}
</script>

<template>
  <UModal
    title="Import attributes"
    description="Paste data your service sends. Every attribute in it that isn't declared yet is added."
    :ui="{ content: 'sm:max-w-xl' }"
  >
    <template #body>
      <div
        v-if="result"
        class="flex flex-col gap-4"
        aria-live="polite"
      >
        <p
          v-if="!result.added.length && !result.skipped.length"
          class="text-sm text-muted"
        >
          The sample holds no attributes.
        </p>

        <div
          v-if="result.added.length"
          class="overflow-hidden rounded-md border border-default"
        >
          <p class="border-b border-default bg-muted/40 px-4 py-2.5 text-xs font-medium text-muted">
            Added
          </p>
          <ul class="divide-y divide-default">
            <li
              v-for="attribute in result.added"
              :key="attribute.id"
              class="flex items-center justify-between gap-3 px-4 py-2 text-sm"
            >
              <span class="truncate font-mono text-highlighted">{{ attribute.path }}</span>
              <UBadge
                :label="attributeTypeLabel(attribute.type)"
                variant="outline"
              />
            </li>
          </ul>
        </div>

        <div
          v-if="result.skipped.length"
          class="overflow-hidden rounded-md border border-default"
        >
          <p class="border-b border-default bg-muted/40 px-4 py-2.5 text-xs font-medium text-muted">
            Skipped
          </p>
          <ul class="divide-y divide-default">
            <li
              v-for="skipped in result.skipped"
              :key="skipped.path"
              class="flex flex-col gap-0.5 px-4 py-2 text-sm"
            >
              <span class="font-mono break-all text-highlighted">{{ skipped.path }}</span>
              <span class="text-xs text-muted">{{ skipped.reason }}</span>
            </li>
          </ul>
        </div>
      </div>

      <UForm
        v-else
        id="attribute-import-form"
        :schema="attributeImportFormSchema"
        :state="state"
        @submit="onSubmit"
        @error="submitted = true"
      >
        <UFormField
          label="Sample"
          name="sample"
          required
          help="A JSON object. Nested objects become dotted paths, such as Rider.city. Booleans are skipped, so send them as strings."
          :eager-validation="submitted"
        >
          <UTextarea
            v-model="state.sample"
            :rows="8"
            :placeholder="placeholder"
            class="w-full"
            :ui="{ base: 'font-mono' }"
          />
        </UFormField>
      </UForm>
    </template>

    <template #footer>
      <UButton
        v-if="result"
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
          form="attribute-import-form"
          label="Import attributes"
          :loading="isLoading"
        />
      </template>
    </template>
  </UModal>
</template>
