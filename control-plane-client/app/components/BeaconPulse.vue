<template>
  <div
    aria-hidden="true"
    class="relative flex size-40 items-center justify-center overflow-hidden"
  >
    <div
      v-for="ring in 3"
      :key="ring"
      class="absolute top-1/2 left-1/2 size-40 animate-beacon-radiate rounded-full border border-primary/30 motion-reduce:hidden"
      :style="{ animationDelay: `${(ring - 1) * -3.3}s` }"
    />
    <div class="relative flex size-14 items-center justify-center rounded-full border border-primary/40 bg-default shadow-[0_0_32px_-6px_var(--ui-primary)]">
      <BeaconMark class="size-7 text-primary" />
    </div>
  </div>
</template>
