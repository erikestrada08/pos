<template>
  <div class="h-full flex flex-col">
    <div
      class="h-14 shrink-0 px-4 flex items-center gap-3 border-b border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900"
    >
      <BaseButton variant="plain" size="sm" icon="back" @click="$router.push('/')">Volver a venta</BaseButton>
      <span class="h-5 w-px bg-zinc-200 dark:bg-zinc-800"></span>
      <h1 class="font-semibold whitespace-nowrap">{{ title }}</h1>
      <span v-if="current" class="text-sm text-zinc-500 hidden sm:inline">Turno {{ shiftNumber }}</span>
      <div class="flex-1"></div>
      <slot name="actions" />
    </div>
    <div class="flex-1 overflow-y-auto">
      <slot />
    </div>
  </div>
</template>

<script>
import { mapState } from 'pinia'
import { useShiftStore } from '../stores/shift'
import { formatShiftNumber } from '../utils/format'
import BaseButton from '../components/base/BaseButton.vue'

/** Páginas secundarias (Movimientos, Devoluciones): barra con «Volver a venta». Requieren caja abierta. */
export default {
  name: 'PageLayout',
  components: { BaseButton },
  props: {
    title: { type: String, required: true },
  },
  computed: {
    ...mapState(useShiftStore, ['current', 'loaded', 'isOpen']),
    shiftNumber() {
      return formatShiftNumber(this.current.id)
    },
    mustLeave() {
      return this.loaded && !this.isOpen
    },
  },
  watch: {
    mustLeave: {
      immediate: true,
      handler(leave) {
        if (leave) this.$router.replace('/')
      },
    },
  },
}
</script>
