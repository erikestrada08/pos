<template>
  <span v-if="isOpen" class="inline-flex items-center gap-2 text-sm whitespace-nowrap">
    <span class="w-2 h-2 rounded-full bg-emerald-500"></span>
    {{ current.registerName }}
    <span class="text-zinc-400 hidden sm:inline">· Turno {{ shiftNumber }}</span>
  </span>
  <span
    v-else-if="loaded"
    class="inline-flex items-center gap-2 text-sm text-rose-600 dark:text-rose-400 whitespace-nowrap"
  >
    <AppIcon name="lock" size="w-3.5 h-3.5" />
    Caja cerrada
  </span>
</template>

<script>
import { mapState } from 'pinia'
import { useShiftStore } from '../../stores/shift'
import { formatShiftNumber } from '../../utils/format'
import AppIcon from '../base/AppIcon.vue'

export default {
  name: 'ShiftStatus',
  components: { AppIcon },
  computed: {
    ...mapState(useShiftStore, ['isOpen', 'current', 'loaded']),
    shiftNumber() {
      return formatShiftNumber(this.current.id)
    },
  },
}
</script>
