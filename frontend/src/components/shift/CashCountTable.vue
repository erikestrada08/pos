<template>
  <div class="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-xl">
    <div class="px-4 h-11 flex items-center border-b border-zinc-200 dark:border-zinc-800">
      <h3 class="text-sm font-semibold">Conteo de efectivo</h3>
    </div>
    <div class="divide-y divide-zinc-100 dark:divide-zinc-800">
      <DenominationRow
        v-for="denomination in denominations"
        :key="denomination"
        :denomination="denomination"
        :model-value="counts[denomination] || 0"
        @update:model-value="setCount(denomination, $event)"
      />
      <div class="px-4 py-1.5 flex items-center gap-3">
        <span class="flex-1 text-sm font-medium">Monedas</span>
        <MoneyInput
          :model-value="coins"
          size="sm"
          width="w-36"
          align="right"
          @update:model-value="$emit('update:coins', $event)"
        />
      </div>
    </div>
    <div
      class="px-4 py-3 flex justify-between items-baseline border-t border-zinc-200 dark:border-zinc-800 bg-zinc-50 dark:bg-zinc-800/40 rounded-b-xl"
    >
      <span class="text-sm font-semibold">Total contado</span>
      <span class="num text-2xl font-semibold tracking-tight">{{ money(total) }}</span>
    </div>
  </div>
</template>

<script>
import { formatMoney } from '../../utils/money'
import MoneyInput from '../base/MoneyInput.vue'
import DenominationRow from './DenominationRow.vue'

/** Conteo por denominación + monedas, con el total contado. */
export default {
  name: 'CashCountTable',
  components: { MoneyInput, DenominationRow },
  props: {
    denominations: { type: Array, required: true },
    /** denominación -> cantidad */
    counts: { type: Object, required: true },
    coins: { type: Number, default: 0 },
  },
  emits: ['update:counts', 'update:coins'],
  computed: {
    total() {
      return this.denominations.reduce((sum, denomination) => sum + denomination * (this.counts[denomination] || 0), 0) + this.coins
    },
  },
  methods: {
    money: formatMoney,
    setCount(denomination, quantity) {
      this.$emit('update:counts', { ...this.counts, [denomination]: quantity })
    },
  },
}
</script>
