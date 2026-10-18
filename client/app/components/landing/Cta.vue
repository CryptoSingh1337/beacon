<template>
  <UContainer class="pb-16 sm:pb-20 lg:pb-24">
    <div class="relative isolate overflow-hidden rounded-3xl border border-default bg-default px-6 py-20 text-center shadow-xl shadow-neutral-900/5 sm:px-16 sm:py-28 dark:shadow-black/40">
      <div
        aria-hidden="true"
        class="pointer-events-none absolute inset-0 -z-10"
      >
        <div class="absolute top-full left-1/2 h-96 w-3xl -translate-1/2 rounded-full bg-primary/20 blur-[100px] dark:bg-primary/25" />
        <div
          v-for="ring in 4"
          :key="ring"
          class="absolute top-full left-1/2 size-[64rem] animate-beacon-radiate rounded-full border border-primary/30 motion-reduce:hidden"
          :style="{ animationDelay: `${(ring - 1) * -2.5}s` }"
        />
        <div class="absolute inset-0 bg-[radial-gradient(var(--ui-border)_1px,transparent_1px)] mask-[radial-gradient(ellipse_at_center,black,transparent_75%)] bg-size-[20px_20px]" />
      </div>

      <BeaconMark class="mx-auto size-12 text-primary" />

      <h2 class="mx-auto mt-8 max-w-2xl text-4xl font-semibold tracking-tight text-balance text-highlighted sm:text-5xl">
        Ship the code once. Decide who sees it later.
      </h2>

      <p class="mx-auto mt-5 max-w-xl text-lg text-pretty text-muted">
        Clone the repository, start the server and evaluate your first rule in a couple of minutes.
      </p>

      <div class="mt-10 flex flex-wrap justify-center gap-3">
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
          label="Star on GitHub"
          icon="i-simple-icons-github"
          color="neutral"
          variant="subtle"
          size="xl"
        />
      </div>
    </div>
  </UContainer>
</template>
