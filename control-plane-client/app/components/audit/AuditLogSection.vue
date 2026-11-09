<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'

const { events, showEnvironment = false, hasNextPage, loading } = defineProps<{
  events: AuditEvent[]
  showEnvironment?: boolean
  hasNextPage: boolean
  loading: boolean
}>()

const emit = defineEmits<{
  load: []
}>()

type AuditRow = AuditEvent & { change: ReturnType<typeof auditChange> }

const rows = computed<AuditRow[]>(() => events.map(event => ({ ...event, change: auditChange(event.type, event.target.name) })))

const columns = computed<TableColumn<AuditRow>[]>(() => [
  { accessorKey: 'created_at', header: 'When' },
  { id: 'actor', header: 'Who' },
  { id: 'change', header: 'Change' },
  ...(showEnvironment ? [{ id: 'environment', header: 'Environment', meta: { class: { th: 'max-sm:hidden', td: 'max-sm:hidden' } } }] : [])
])

const section = useTemplateRef('section')
const rowHeight = 45
const virtualize = {
  estimateSize: rowHeight,
  initialRect: { width: 0, height: events.length * rowHeight },
  getScrollElement: () => section.value?.scroller ?? null
}
</script>

<template>
  <PanelSection
    ref="section"
    scroll
  >
    <UTable
      :data="rows"
      :columns="columns"
      :virtualize="virtualize"
    >
      <template #created_at-cell="{ row }">
        <NuxtTime
          :datetime="row.original.created_at"
          date-style="medium"
          time-style="short"
          class="text-muted"
        />
      </template>

      <template #actor-cell="{ row }">
        <div class="flex items-center gap-2">
          <UUser
            :name="row.original.actor.name"
            :description="row.original.actor.email"
            :avatar="{ src: row.original.actor.image, alt: row.original.actor.name }"
          />
          <template v-if="row.original.mcp">
            <span class="text-muted">via MCP</span>
            <UBadge
              :label="row.original.mcp.name"
              :title="row.original.mcp.name"
              icon="i-lucide-plug"
              class="max-w-56 font-mono"
            />
          </template>
          <template v-else-if="row.original.api_key">
            <span class="text-muted">via</span>
            <UBadge
              :label="row.original.api_key.name"
              icon="i-lucide-key-round"
              class="font-mono"
            />
          </template>
        </div>
      </template>

      <template #change-cell="{ row: { original: { change, target, type } } }">
        <template v-if="change">
          {{ change.before }}<span
            v-if="change.after !== undefined"
            class="font-medium text-highlighted"
            :class="{ 'font-mono': change.mono }"
          >{{ target.name }}</span>{{ change.after }}
        </template>
        <template v-else>
          <UBadge
            :label="type"
            class="font-mono"
          />
          <span class="ms-2 font-medium text-highlighted">{{ target.name }}</span>
        </template>
      </template>

      <template #environment-cell="{ row }">
        <span
          v-if="row.original.environment"
          class="text-highlighted"
        >{{ row.original.environment.name }}</span>
        <span
          v-else
          class="text-muted"
        >—</span>
      </template>
    </UTable>

    <ListMore
      :has-next-page="hasNextPage"
      :loading="loading"
      @load="emit('load')"
    />
  </PanelSection>
</template>
