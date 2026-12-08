<template>
  <div class="px-4 pt-3 pb-2 border-t border-zinc-200 dark:border-zinc-800 space-y-1 text-sm">
    <div class="flex justify-between text-zinc-500">
      <span>Subtotal</span>
      <span class="num">{{ text }}</span>
    </div>
    <div class="flex justify-between items-baseline">
      <span class="font-medium">Total</span>
      <span class="num text-2xl font-semibold tracking-tight">{{ text }}</span>
    </div>
  </div>
</template>

<script>
import { mapState } from 'pinia'
import { useCartStore } from '../../stores/cart'
import { formatMoney } from '../../utils/money'

export default {
  name: 'CartTotals',
  computed: {
    ...mapState(useCartStore, ['total']),
    text() {
      return formatMoney(this.total)
    },
  },
}
</script>
