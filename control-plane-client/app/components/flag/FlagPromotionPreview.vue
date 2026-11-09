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

const count = computed(() => pairs.length)
const tooMany = computed(() => count.value > maxPromotedFlags)

const previews = computed(() => tooMany.value
  ? []
  : pairs.map((pair) => {
      const comparisons = comparePromotion(pair)
      return {
        pair,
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
  >
    <p
      v-if="!count || tooMany"
      class="px-4 pt-2 pb-5 text-sm text-muted sm:px-6"
    >
      {{ tooMany ? `Select at most ${maxPromotedFlags} flags to see what changes.` : 'Pick the flags to promote.' }}
    </p>

    <ul
      v-else
      class="divide-y divide-default border-t border-default"
    >
      <li
        v-for="preview in previews"
        :key="preview.pair.source.key"
        class="flex flex-col gap-4 px-4 py-4 sm:px-6"
      >
        <div class="flex flex-wrap items-center gap-2">
          <p class="font-semibold text-highlighted">
            {{ preview.pair.source.name }}
          </p>
          <CopyableKey :value="preview.pair.source.key" />
          <UBadge
            v-if="preview.created"
            :label="`New in ${to.name}, off`"
            color="success"
            icon="i-lucide-plus"
          />
        </div>

        <p
          v-if="!preview.comparisons.length"
          class="text-sm text-muted"
        >
          Same in both environments.
        </p>

        <FlagVersionChange
          v-for="comparison in preview.comparisons"
          :key="comparison.key"
          :comparison="comparison"
          :before-label="`${to.name} now`"
          after-label="After promotion"
          :absent="{ before: `Not in ${to.name}`, after: 'Removed by promotion' }"
          :single="preview.created"
        />
      </li>
    </ul>

    <div
      v-if="count"
      class="sticky bottom-0 z-10 -mt-px flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-y border-default bg-default px-4 py-3 sm:px-6"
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
