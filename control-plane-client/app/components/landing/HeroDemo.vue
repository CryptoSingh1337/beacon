<script setup lang="ts">
interface ConnectedService {
  name: string
  version: number
  enabled: boolean
  received: number
}

const rules = [
  'Rider.city == "BANGALORE" and Rider.age > 20',
  'Rider.city in one of ["BANGALORE", "DELHI"]',
  'Rider.tags in all of ["vip", "new"] or Rider.age > 60'
]

const fanOutPaths = [
  'M0 120 C48 120 48 40 96 40',
  'M0 120 L96 120',
  'M0 120 C48 120 48 200 96 200'
]

const enabled = ref(true)
const ruleIndex = ref(0)
const version = ref(14)
const published = ref(0)
const sent = ref(0)
const broadcast = ref(0)
const autoplaying = ref(false)
const services = reactive<ConnectedService[]>([
  { name: 'checkout-api', version: 14, enabled: true, received: 0 },
  { name: 'rider-app', version: 14, enabled: true, received: 0 },
  { name: 'pricing-service', version: 14, enabled: true, received: 0 }
])

const synced = computed(() => services.every(service => service.received === published.value))
const announcement = computed(() => {
  if (autoplaying.value || !synced.value) return ''
  return `Version ${version.value} of new-checkout is ${enabled.value ? 'enabled' : 'disabled'} on all ${services.length} services.`
})

const timers = new Set<ReturnType<typeof setTimeout>>()
let autoplayTimer: ReturnType<typeof setInterval> | undefined
let reducedMotion = false
const paused = ref(false)

function later(callback: () => void, delay: number) {
  const timer = setTimeout(() => {
    timers.delete(timer)
    callback()
  }, delay)
  timers.add(timer)
}

function publish() {
  published.value++
  const update = { version: version.value, enabled: enabled.value }

  const deliver = (service: ConnectedService) => {
    service.version = update.version
    service.enabled = update.enabled
    service.received++
  }

  if (reducedMotion) {
    services.forEach(deliver)
    return
  }

  sent.value++
  later(() => {
    broadcast.value++
    services.forEach((service, index) => later(() => deliver(service), 500 + index * 90))
  }, 420)
}

function stopAutoplay() {
  clearInterval(autoplayTimer)
  autoplaying.value = false
}

function setEnabled(value: boolean) {
  stopAutoplay()
  enabled.value = value
  publish()
}

function nextRule() {
  ruleIndex.value = (ruleIndex.value + 1) % rules.length
  version.value++
}

function changeRule() {
  stopAutoplay()
  nextRule()
  publish()
}

onMounted(() => {
  reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (reducedMotion) return

  let tick = 0
  autoplaying.value = true
  autoplayTimer = setInterval(() => {
    if (paused.value || document.hidden) return
    if (tick++ % 2 === 0) nextRule()
    else enabled.value = !enabled.value
    publish()
  }, 3600)
})

onBeforeUnmount(() => {
  stopAutoplay()
  timers.forEach(clearTimeout)
})
</script>

<template>
  <div class="relative mx-auto w-full max-w-5xl">
    <div
      aria-hidden="true"
      class="absolute -inset-x-4 -inset-y-4 -z-10 rounded-[2.5rem] bg-primary/10 blur-3xl sm:-inset-x-6"
    />

    <section
      aria-label="Interactive demo: publish a flag change to connected services"
      class="overflow-hidden rounded-2xl border border-default bg-default/85 text-left shadow-2xl shadow-neutral-900/10 backdrop-blur-md dark:shadow-black/50"
      @pointerenter="paused = true"
      @pointerleave="paused = false"
      @focusin="paused = true"
      @focusout="paused = false"
    >
      <header class="flex items-center justify-between gap-4 border-b border-default bg-muted/60 px-4 py-2.5">
        <div class="flex min-w-0 items-center gap-1.5 font-mono text-xs text-muted">
          <BeaconMark class="me-1 size-4 shrink-0 text-primary" />
          <span class="hidden truncate sm:inline">rider-platform</span>
          <UIcon
            name="i-lucide-chevron-right"
            class="hidden size-3.5 shrink-0 text-dimmed sm:block"
          />
          <span class="truncate text-highlighted">production</span>
        </div>

        <div class="flex shrink-0 items-center gap-2 font-mono text-xs text-muted">
          <span class="relative flex size-2">
            <span class="absolute inline-flex size-full animate-ping rounded-full bg-emerald-500 opacity-60 motion-reduce:hidden" />
            <span class="relative inline-flex size-2 rounded-full bg-emerald-500" />
          </span>
          <span class="hidden sm:inline">{{ services.length }} services connected</span>
          <span class="sm:hidden">{{ services.length }} connected</span>
        </div>
      </header>

      <div class="relative bg-[radial-gradient(var(--ui-border)_1px,transparent_1px)] bg-size-[18px_18px] p-4 sm:p-6 lg:p-8">
        <div class="flex flex-col lg:grid lg:grid-cols-[minmax(0,1fr)_6rem_4rem_6rem_minmax(0,0.85fr)] lg:items-center">
          <div class="rounded-xl border border-default bg-default p-4 shadow-sm sm:p-5">
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <p class="font-semibold text-highlighted">
                  New checkout flow
                </p>
                <p class="mt-0.5 font-mono text-xs text-muted">
                  new-checkout · boolean
                </p>
              </div>

              <USwitch
                :model-value="enabled"
                aria-label="Enable new-checkout"
                size="lg"
                @update:model-value="setEnabled"
              />
            </div>

            <div class="mt-4 rounded-lg border border-default bg-muted/50 p-3">
              <div class="flex items-center justify-between gap-2">
                <span class="font-mono text-[11px] font-medium tracking-widest text-muted uppercase">Rule</span>

                <UButton
                  label="Change rule"
                  icon="i-lucide-shuffle"
                  color="neutral"
                  variant="ghost"
                  size="xs"
                  class="-my-1 -me-1.5"
                  @click="changeRule"
                />
              </div>

              <p class="mt-2 min-h-12 font-mono text-[13px]/6 break-words whitespace-pre-wrap">
                <HighlightedCode
                  :code="rules[ruleIndex]!"
                  language="rule"
                />
              </p>
            </div>

            <div class="mt-4 flex items-center justify-between gap-3 font-mono text-xs">
              <span class="text-muted">v{{ version }} · {{ enabled ? 'enabled' : 'disabled' }}</span>

              <span
                v-if="synced"
                class="flex items-center gap-1.5 text-emerald-700 dark:text-emerald-400"
              >
                <UIcon
                  name="i-lucide-circle-check"
                  class="size-3.5"
                />
                Live on {{ services.length }} services
              </span>
              <span
                v-else
                class="flex items-center gap-1.5 text-primary"
              >
                <UIcon
                  name="i-lucide-radio"
                  class="size-3.5"
                />
                Broadcasting
              </span>
            </div>
          </div>

          <div class="relative hidden h-px bg-linear-to-r from-(--ui-border-accented) to-primary/60 lg:block">
            <span
              v-if="sent"
              :key="sent"
              class="absolute top-1/2 size-2 -translate-1/2 animate-signal-x rounded-full bg-primary shadow-[0_0_12px_2px_var(--ui-primary)]"
            />
          </div>

          <div class="relative mx-auto h-10 w-px bg-linear-to-b from-(--ui-border-accented) to-primary/60 lg:hidden">
            <span
              v-if="sent"
              :key="sent"
              class="absolute left-1/2 size-2 -translate-1/2 animate-signal-y rounded-full bg-primary shadow-[0_0_12px_2px_var(--ui-primary)]"
            />
          </div>

          <div class="relative mx-auto flex size-16 items-center justify-center rounded-full border border-primary/40 bg-default shadow-[0_0_48px_-12px_var(--ui-primary)]">
            <template v-if="broadcast">
              <span
                :key="`inner-${broadcast}`"
                class="absolute inset-0 animate-beacon-ping rounded-full border-2 border-primary"
              />
              <span
                :key="`outer-${broadcast}`"
                class="absolute inset-0 animate-beacon-ping rounded-full border border-primary [animation-delay:180ms]"
              />
            </template>

            <BeaconMark class="size-8 text-primary" />

            <span class="absolute top-1/2 left-full ms-3 -translate-y-1/2 font-mono text-[11px] whitespace-nowrap text-muted lg:top-full lg:left-1/2 lg:ms-0 lg:mt-3 lg:-translate-x-1/2 lg:translate-y-0">beacon server</span>
          </div>

          <div class="relative hidden h-60 lg:block">
            <svg
              class="absolute inset-0 size-full"
              viewBox="0 0 96 240"
              fill="none"
              aria-hidden="true"
            >
              <defs>
                <linearGradient
                  id="fan-out-stroke"
                  x1="0"
                  y1="0"
                  x2="96"
                  y2="0"
                  gradientUnits="userSpaceOnUse"
                >
                  <stop
                    offset="0"
                    style="stop-color: var(--ui-primary); stop-opacity: 0.6"
                  />
                  <stop
                    offset="1"
                    style="stop-color: var(--ui-border-accented)"
                  />
                </linearGradient>
              </defs>
              <path
                v-for="path in fanOutPaths"
                :key="path"
                :d="path"
                stroke="url(#fan-out-stroke)"
              />
            </svg>

            <template v-if="broadcast">
              <span
                v-for="(path, index) in fanOutPaths"
                :key="`${broadcast}-${index}`"
                class="absolute top-0 left-0 size-2 animate-signal-path rounded-full bg-primary shadow-[0_0_12px_2px_var(--ui-primary)]"
                :style="{ offsetPath: `path('${path}')`, animationDelay: `${index * 90}ms` }"
              />
            </template>
          </div>

          <div class="relative mx-auto h-10 w-px bg-linear-to-b from-primary/60 to-(--ui-border-accented) lg:hidden">
            <span
              v-if="broadcast"
              :key="broadcast"
              class="absolute left-1/2 size-2 -translate-1/2 animate-signal-y rounded-full bg-primary shadow-[0_0_12px_2px_var(--ui-primary)]"
            />
          </div>

          <ul class="flex flex-col gap-2 lg:grid lg:h-60 lg:grid-rows-3 lg:gap-0">
            <li
              v-for="service in services"
              :key="service.name"
              class="lg:flex lg:items-center"
            >
              <div class="relative flex w-full items-center gap-3 rounded-xl border border-default bg-default px-3.5 py-2.5 shadow-sm">
                <span
                  v-if="service.received"
                  :key="service.received"
                  class="pointer-events-none absolute -inset-px animate-flash rounded-xl bg-primary/5 ring-2 ring-primary"
                />

                <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-elevated">
                  <UIcon
                    name="i-lucide-server"
                    class="size-4 text-muted"
                  />
                </span>

                <span class="min-w-0 flex-1">
                  <span class="block truncate text-sm font-medium text-highlighted">{{ service.name }}</span>
                  <span class="block truncate font-mono text-xs text-muted">new-checkout · v{{ service.version }}</span>
                </span>

                <UBadge
                  :label="service.enabled ? 'on' : 'off'"
                  :color="service.enabled ? 'primary' : 'neutral'"
                  variant="subtle"
                  class="min-w-10 justify-center font-mono"
                />
              </div>
            </li>
          </ul>
        </div>
      </div>

      <footer class="flex items-center gap-2 border-t border-default px-4 py-2.5 text-xs text-muted">
        <UIcon
          name="i-lucide-mouse-pointer-click"
          class="size-3.5 shrink-0"
        />
        Flip the switch or change the rule to push an update. Every service applies it without restarting.
      </footer>

      <p
        class="sr-only"
        aria-live="polite"
      >
        {{ announcement }}
      </p>
    </section>
  </div>
</template>
