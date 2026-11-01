<template>
  <div class="flex min-h-svh flex-col items-center bg-default bg-[radial-gradient(var(--ui-border)_1px,transparent_1px)] bg-size-[16px_16px] px-4 pt-10 pb-8 text-sm sm:pt-[12vh]">
    <ULink
      to="/"
      aria-label="Beacon home"
      class="mb-6 flex items-center gap-2"
    >
      <BeaconMark class="size-6 text-primary" />
      <span class="text-lg font-semibold tracking-tight text-highlighted">beacon</span>
    </ULink>

    <main class="w-full max-w-100">
      <slot />
    </main>
  </div>
</template>
