<script setup lang="ts">
import { LazyEnvironmentModal } from '#components'

const { project } = defineProps<{
  project: Project
}>()

useSeoMeta({ title: () => project.name })

const access = useProjectAccess()
const environmentModal = useOverlay().create(LazyEnvironmentModal)
const { environmentsQuery } = useEnvironments()
const { data: environments } = useQuery(environmentsQuery(project.key))

const roles = computed(() => access.roles(project.id))
const canCreate = computed(() => access.can(project, 'environment:create'))

function openEnvironmentModal() {
  environmentModal.open({ projectKey: project.key })
}
</script>

<template>
  <UDashboardPanel>
    <template #header>
      <UPageHeader
        :title="project.name"
        :description="project.description ?? undefined"
      >
        <template #links>
          <UButton
            v-if="canCreate && environments?.length && environments?.length > 0"
            label="New environment"
            icon="i-lucide-plus"
            @click="openEnvironmentModal"
          />
        </template>
      </UPageHeader>
    </template>

    <template #body>
      <dl class="grid gap-px overflow-hidden border border-default bg-(--ui-border) sm:grid-cols-3">
        <div class="bg-default p-4">
          <dt class="font-mono text-[11px] text-muted">
            Environments
          </dt>
          <dd class="mt-2 font-mono text-2xl font-semibold tracking-tight text-highlighted">
            {{ environments?.length ?? 0 }}
          </dd>
        </div>

        <div class="bg-default p-4">
          <dt class="font-mono text-[11px] text-muted">
            Your roles
          </dt>
          <dd
            v-if="roles"
            class="mt-2 text-lg font-semibold text-highlighted"
          >
            {{ roles }}
          </dd>
        </div>

        <div class="bg-default p-4">
          <dt class="font-mono text-[11px] text-muted">
            Created
          </dt>
          <dd class="mt-2 text-lg font-semibold text-highlighted">
            <NuxtTime
              :datetime="project.created_at"
              date-style="medium"
            />
          </dd>
        </div>
      </dl>

      <section
        v-if="environments?.length"
        class="border border-default"
      >
        <div class="flex items-center justify-between gap-3 border-b border-default bg-muted/40 px-4 py-2.5">
          <h2 class="font-mono text-[11px] text-muted">
            Environments
          </h2>
          <ULink
            :to="`/projects/${project.key}/environments`"
            class="text-sm text-muted hover:text-highlighted"
          >
            View all
          </ULink>
        </div>

        <ul class="divide-y divide-default">
          <li
            v-for="environment in environments.slice(0, 5)"
            :key="environment.id"
            class="flex items-center justify-between gap-4 px-4 py-3"
          >
            <div class="min-w-0">
              <p class="truncate text-sm font-medium text-highlighted">
                {{ environment.name }}
              </p>
              <p
                v-if="environment.description"
                class="truncate text-sm text-muted"
              >
                {{ environment.description }}
              </p>
            </div>
            <CopyableKey :value="environment.key" />
          </li>
        </ul>
      </section>

      <UEmpty
        v-else
        icon="i-lucide-layers"
        title="Add your first environment"
        :description="canCreate ? 'Environments separate the stages you ship to, like development and production.' : 'This project has no environments yet. Someone who can create environments needs to add the first one.'"
        :actions="canCreate ? [{ label: 'New environment', icon: 'i-lucide-plus', onClick: openEnvironmentModal }] : []"
      />
    </template>
  </UDashboardPanel>
</template>
