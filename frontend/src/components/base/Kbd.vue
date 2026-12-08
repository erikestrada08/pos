<template>
  <kbd
    :class="[
      'inline-block font-sans font-medium text-[10px] leading-none px-[5px] py-[3px] rounded-[5px] border opacity-70',
      inverse ? 'border-white/40 text-white' : 'border-zinc-400/30',
    ]"
  >
    <slot />
  </kbd>
</template>

<script>
export default {
  name: 'Kbd',
  props: {
    /** Para usar encima de botones de color (borde y texto blancos). */
    inverse: { type: Boolean, default: false },
  },
}
</script>
