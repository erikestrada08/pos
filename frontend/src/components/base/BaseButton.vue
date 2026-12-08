<template>
  <button :type="type" :disabled="disabled" :class="classes" @click="$emit('click', $event)">
    <AppIcon v-if="icon" :name="icon" :size="iconSize" />
    <slot />
  </button>
</template>

<script>
import AppIcon from './AppIcon.vue'

const VARIANTS = {
  primary:
    'bg-emerald-600 hover:bg-emerald-700 text-white font-medium focus-visible:ring-2 focus-visible:ring-emerald-500/50 ' +
    'focus-visible:ring-offset-2 dark:focus-visible:ring-offset-zinc-900',
  ghost: 'border border-zinc-200 dark:border-zinc-700 hover:bg-zinc-100 dark:hover:bg-zinc-800',
  dark:
    'bg-zinc-900 hover:bg-zinc-800 text-white dark:bg-white dark:text-zinc-900 dark:hover:bg-zinc-200 font-medium',
  plain: 'text-zinc-600 dark:text-zinc-400 hover:bg-zinc-100 dark:hover:bg-zinc-800',
  active: 'bg-zinc-100 dark:bg-zinc-800 font-medium',
}

const SIZES = {
  xs: 'h-9 px-3 text-xs',
  sm: 'h-9 px-3 text-sm',
  md: 'h-10 px-4 text-sm',
  lg: 'h-11 px-4 text-sm',
  xl: 'h-12 px-4 text-base',
}

const SQUARE = { sm: 'h-9 w-9', md: 'h-10 w-10', lg: 'h-11 w-11', xl: 'h-12 w-12' }

export default {
  name: 'BaseButton',
  components: { AppIcon },
  props: {
    variant: { type: String, default: 'ghost' },
    size: { type: String, default: 'md' },
    icon: { type: String, default: '' },
    iconSize: { type: String, default: 'w-4 h-4' },
    square: { type: Boolean, default: false },
    block: { type: Boolean, default: false },
    disabled: { type: Boolean, default: false },
    type: { type: String, default: 'button' },
  },
  emits: ['click'],
  computed: {
    classes() {
      return [
        'inline-flex items-center justify-center gap-2 rounded-lg transition whitespace-nowrap focus:outline-none',
        'disabled:opacity-40 disabled:pointer-events-none',
        VARIANTS[this.variant] || VARIANTS.ghost,
        this.square ? SQUARE[this.size] : SIZES[this.size],
        this.block ? 'w-full' : '',
      ]
    },
  },
}
</script>
