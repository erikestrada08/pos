<template>
  <div class="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-xl">
    <div class="px-5 h-14 flex items-center justify-between border-b border-zinc-200 dark:border-zinc-800">
      <h3 class="text-sm font-semibold">Historial del turno</h3>
      <div class="text-xs flex gap-4 text-zinc-500">
        <span>Ingresos <b class="num font-medium text-emerald-600 dark:text-emerald-400">+{{ money(totalIn) }}</b></span>
        <span>Egresos <b class="num font-medium text-rose-600 dark:text-rose-400">-{{ money(totalOut) }}</b></span>
      </div>
    </div>
    <div class="divide-y divide-zinc-100 dark:divide-zinc-800">
      <MovementRow v-for="cashMovement in newestFirst" :key="cashMovement.id" :movement="cashMovement" />
      <p v-if="!newestFirst.length" class="px-5 py-12 text-center text-sm text-zinc-500">
        Aún no hay movimientos en este turno
      </p>
    </div>
  </div>
</template>

<script>
import { mapState } from 'pinia'
import { useMovementsStore } from '../../stores/movements'
import { formatMoney } from '../../utils/money'
import MovementRow from './MovementRow.vue'

export default {
  name: 'MovementHistory',
  components: { MovementRow },
  computed: {
    ...mapState(useMovementsStore, ['newestFirst', 'totalIn', 'totalOut']),
  },
  methods: {
    money: formatMoney,
  },
}
</script>
