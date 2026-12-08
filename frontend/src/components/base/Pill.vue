<template>
  <button type="button" :disabled="disabled" :class="classes" @click="$emit('click', $event)">
    <slot />
  </button>
</template>

<script>
const SIZES = {
  xs: 'h-7 px-2.5 text-xs',
  sm: 'h-8 px-2.5 text-xs',
  md: 'h-8 px-3 text-sm',
}

const VARIANTS = {
  solid: 'bg-zinc-100 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-300 hover:bg-zinc-200 dark:hover:bg-zinc-700',
  dashed:
    'border border-dashed border-zinc-300 dark:border-zinc-700 hover:border-emerald-500 hover:text-emerald-700 dark:hover:text-emerald-400',
}

/** Pastilla seleccionable: categorías, sugerencias y facturas recientes. */
export default {
  name: 'Pill',
  props: {
    active: { type: Boolean, default: false },
    variant: { type: String, default: 'solid' },
    size: { type: String, default: 'md' },
    disabled: { type: Boolean, default: false },
  },
  emits: ['click'],
  computed: {
    classes() {
      return [
        'inline-flex items-center gap-1.5 rounded-full whitespace-nowrap transition disabled:opacity-40 disabled:pointer-events-none',
        SIZES[this.size],
        this.active ? 'bg-zinc-900 text-white dark:bg-white dark:text-zinc-900' : VARIANTS[this.variant],
      ]
    },
  },
}
</script>
