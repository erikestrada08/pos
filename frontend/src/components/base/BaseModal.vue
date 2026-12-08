<template>
  <Teleport to="body">
    <div class="fixed inset-0 z-40 bg-zinc-950/40 grid place-items-center p-4" @click.self="$emit('close')">
      <div
        :class="['anim-fade w-full bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-xl shadow-xl', widthClass]"
        role="dialog"
        aria-modal="true"
      >
        <slot />
      </div>
    </div>
  </Teleport>
</template>

<script>
const WIDTHS = { sm: 'max-w-[440px]', md: 'max-w-[560px]' }

/** Fondo oscuro y diálogo centrado. Esc lo maneja AppLayout (ui.closeModal). */
export default {
  name: 'BaseModal',
  props: {
    width: { type: String, default: 'sm' },
  },
  emits: ['close'],
  computed: {
    widthClass() {
      return WIDTHS[this.width] || WIDTHS.sm
    },
  },
}
</script>
