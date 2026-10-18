<template>
  <UPageHero
    :ui="{
      container: 'pt-16 pb-20 sm:pt-24 sm:pb-28 lg:pt-24 lg:pb-32 gap-14 sm:gap-y-16',
      title: 'text-5xl sm:text-7xl font-semibold tracking-tight text-balance',
      root: 'overflow-x-clip',
      description: 'mx-auto max-w-2xl'
    }"
  >
    <template #top>
      <LandingHeroBackground />
    </template>

    <template #headline>
      <UButton
        :to="repoLinks.benchmarks"
        target="_blank"
        color="neutral"
        variant="outline"
        size="sm"
        class="rounded-full bg-default/70 ps-3 pe-2.5 backdrop-blur"
      >
        <span class="relative flex size-2">
          <span class="absolute inline-flex size-full animate-ping rounded-full bg-primary opacity-60 motion-reduce:hidden" />
          <span class="relative inline-flex size-2 rounded-full bg-primary" />
        </span>
        <span class="text-highlighted">Rule checks in ~400 ns</span>
        <span class="hidden text-muted sm:inline">Read the benchmarks</span>
        <UIcon
          name="i-lucide-arrow-right"
          class="size-3.5 text-muted"
        />
      </UButton>
    </template>

    <template #title>
      Flip features,
      <span class="block bg-linear-to-r from-amber-600 to-orange-700 bg-clip-text pb-2 text-transparent dark:from-amber-300 dark:to-orange-400">not deploys.</span>
    </template>

    <template #description>
      Beacon is a feature flag platform written in Go. Write targeting rules as plain expressions, change them whenever you like, and every connected service picks up the change over Server-Sent Events. No redeploy, no restart.
    </template>

    <template #links>
      <UButton
        :to="repoLinks.gettingStarted"
        target="_blank"
        label="Get started"
        trailing-icon="i-lucide-arrow-right"
        size="xl"
      />

      <UButton
        :to="repoLinks.repository"
        target="_blank"
        label="View on GitHub"
        icon="i-simple-icons-github"
        color="neutral"
        variant="subtle"
        size="xl"
      />
    </template>

    <LandingHeroDemo />
  </UPageHero>
</template>
