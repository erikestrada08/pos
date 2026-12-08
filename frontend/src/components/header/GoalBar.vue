<template>
  <div
    class="h-11 shrink-0 flex items-center gap-4 px-4 border-b border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 text-sm whitespace-nowrap overflow-hidden"
  >
    <template v-if="isOpen">
      <span class="text-zinc-500">Meta turno</span>
      <div class="w-28 sm:w-48 h-1.5 rounded-full bg-zinc-100 dark:bg-zinc-800 overflow-hidden">
        <div
          class="h-full bg-emerald-500 rounded-full transition-all duration-500"
          :style="{ width: goalProgress + '%' }"
        ></div>
      </div>
      <span class="num font-medium">{{ Math.round(goalProgress) }}%</span>
      <span class="num text-zinc-500 hidden sm:inline">{{ compact(netSales) }} / {{ compact(salesGoal) }}</span>
      <span class="hidden md:inline text-zinc-300 dark:text-zinc-700">|</span>
      <span class="hidden md:inline text-zinc-500">
        Tickets <b class="num font-medium text-zinc-900 dark:text-zinc-100">{{ tickets }}</b>
      </span>
      <span class="hidden md:inline text-zinc-500">
        Promedio <b class="num font-medium text-zinc-900 dark:text-zinc-100">{{ compact(averageTicket) }}</b>
      </span>
    </template>
    <span v-else class="text-zinc-400">Meta del turno: inactiva</span>
    <div class="flex-1"></div>
    <span class="hidden xl:inline-flex items-center gap-1 text-xs text-zinc-400">
      <Kbd>F2</Kbd> buscar &nbsp;<Kbd>F9</Kbd> cobrar &nbsp;<Kbd>Esc</Kbd> volver
    </span>
  </div>
</template>

<script>
import { mapState } from 'pinia'
import { useShiftStore } from '../../stores/shift'
import { formatCompact } from '../../utils/money'
import Kbd from '../base/Kbd.vue'

export default {
  name: 'GoalBar',
  components: { Kbd },
  computed: {
    ...mapState(useShiftStore, ['isOpen', 'netSales', 'salesGoal', 'goalProgress', 'tickets', 'averageTicket']),
  },
  methods: {
    compact: formatCompact,
  },
}
</script>
