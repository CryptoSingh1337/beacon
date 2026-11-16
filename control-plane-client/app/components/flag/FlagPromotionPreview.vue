<script setup lang="ts">
const { from, to, pairs, canPromote, canCreate, promoting } = defineProps<{
  from: Environment
  to: Environment
  pairs: FlagPair[]
  canPromote: boolean
  canCreate: boolean
  promoting?: boolean
}>()

const emit = defineEmits<{
  promote: []
}>()

const open = defineModel<string>('open')

const count = computed(() => pairs.length)
const tooMany = computed(() => count.value > maxPromotedFlags)

const previews = computed(() => tooMany.value
  ? []
  : pairs.map((pair) => {
      const comparisons = comparePromotion(pair)
      return {
        value: pair.source.key,
        pair,
        summary: promotionSummary(pair),
        created: !pair.target,
        comparisons: pair.target
          ? comparisons.filter(comparison => comparison.status !== 'unchanged')
          : comparisons.filter(comparison => comparison.after !== null)
      }
    }))

const title = computed(() => count.value ? `Promoting ${count.value} ${count.value === 1 ? 'flag' : 'flags'}` : 'Promotion')

const locked = computed(() => {
  if (!canPromote) {
    return `Promoting needs permission to edit flags in ${to.name}.`
  }
  if (!canCreate && pairs.some(pair => !pair.target)) {
    return `Creating flags in ${to.name} needs permission to create them.`
  }
  return null
})
</script>

<template>
  <PanelSection
    :title="title"
    :description="`${from.name} to ${to.name}`"
    flush
    class="flex flex-col"
  >
    <p
      v-if="!count || tooMany"
      class="px-4 pt-2 pb-5 text-sm text-muted sm:px-6"
    >
      {{ tooMany ? `Select at most ${maxPromotedFlags} flags to see what changes.` : 'Pick the flags to promote.' }}
    </p>

    <UAccordion
      v-else
      v-model="open"
      :items="previews"
      :ui="{ label: 'flex min-w-0 flex-1 items-center gap-2', body: 'flex flex-col gap-4' }"
      class="border-t border-default"
    >
      <template #default="{ item }">
        <span
          :title="item.pair.source.name"
          class="truncate font-semibold text-highlighted"
        >{{ item.pair.source.name }}</span>
        <span
          :title="item.pair.source.key"
          class="truncate font-mono text-xs font-normal text-muted"
        >{{ item.pair.source.key }}</span>
        <UBadge
          v-if="item.created"
          :label="`New in ${to.name}, off`"
          color="success"
          icon="i-lucide-plus"
          class="ms-auto shrink-0"
        />
        <span
          v-else
          :title="item.summary"
          class="ms-auto max-w-1/2 shrink-0 truncate text-xs font-normal text-muted"
        >{{ item.summary }}</span>
      </template>

      <template #body="{ item }">
        <p
          v-if="!item.comparisons.length"
          class="text-sm text-muted"
        >
          Same in both environments.
        </p>

        <FlagVersionChange
          v-for="comparison in item.comparisons"
          :key="comparison.key"
          :comparison="comparison"
          :before-label="`${to.name} now`"
          after-label="After promotion"
          :absent="{ before: `Not in ${to.name}`, after: 'Removed by promotion' }"
          :single="item.created"
        />
      </template>
    </UAccordion>

    <div
      v-if="count"
      class="sticky bottom-0 z-10 mt-auto flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-y border-default bg-default px-4 py-3 sm:px-6"
    >
      <p class="text-xs text-muted">
        {{ count === 1 ? `${to.name} keeps the flag's on/off switch.` : `All ${count} apply or none do. ${to.name} keeps each flag's on/off switch.` }}
        <template v-if="to.protected">
          {{ to.name }} is protected, so promoting waits for approval.
        </template>
      </p>

      <UButton
        v-if="!locked"
        :label="to.protected ? 'Request approval' : count === 1 ? 'Promote flag' : `Promote ${count} flags`"
        :disabled="tooMany"
        :loading="promoting"
        class="ms-auto"
        @click="emit('promote')"
      />
      <p
        v-else
        class="flex items-center gap-1.5 text-xs text-muted"
      >
        <UIcon
          name="i-lucide-lock"
          class="size-3.5 shrink-0"
        />
        {{ locked }}
      </p>
    </div>
  </PanelSection>
</template>
