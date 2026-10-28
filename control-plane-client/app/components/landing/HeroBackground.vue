<template>
  <div
    aria-hidden="true"
    class="pointer-events-none absolute inset-0 -z-10 overflow-hidden"
  >
    <div class="absolute inset-0 bg-[linear-gradient(to_right,var(--ui-border)_1px,transparent_1px),linear-gradient(to_bottom,var(--ui-border)_1px,transparent_1px)] mask-[radial-gradient(ellipse_70%_55%_at_50%_0%,black,transparent)] bg-size-[4rem_4rem] opacity-70" />

    <div class="absolute top-0 left-1/2 h-112 w-5xl -translate-1/2 rounded-full bg-primary/20 blur-[120px] dark:bg-primary/15" />

    <div
      v-for="ring in 4"
      :key="ring"
      class="absolute top-0 left-1/2 size-[80rem] animate-beacon-radiate rounded-full border border-primary/30 motion-reduce:hidden"
      :style="{ animationDelay: `${(ring - 1) * -2.5}s` }"
    />

    <div class="absolute inset-x-0 bottom-0 h-40 bg-linear-to-b from-transparent to-(--ui-bg-elevated) dark:to-(--ui-bg)" />
  </div>
</template>
