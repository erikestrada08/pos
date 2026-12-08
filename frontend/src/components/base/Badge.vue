<template>
  <span :class="['inline-flex items-center font-medium rounded-full whitespace-nowrap', sizeClass, toneClass]">
    <slot />
  </span>
</template>

<script>
const TONES = {
  emerald: 'bg-emerald-50 text-emerald-700 dark:bg-emerald-500/10 dark:text-emerald-400',
  rose: 'bg-rose-50 text-rose-700 dark:bg-rose-500/10 dark:text-rose-400',
  amber: 'bg-amber-50 text-amber-700 dark:bg-amber-500/10 dark:text-amber-400',
  zinc: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300',
}

/** Etiqueta de color: Ingreso, Egreso, Devuelto, Cuadre exacto… */
export default {
  name: 'Badge',
  props: {
    tone: { type: String, default: 'zinc' },
    size: { type: String, default: 'sm' },
  },
  computed: {
    toneClass() {
      return TONES[this.tone] || TONES.zinc
    },
    sizeClass() {
      return this.size === 'md' ? 'text-xs px-2.5 py-1' : 'text-[11px] px-2 py-0.5'
    },
  },
}
</script>
