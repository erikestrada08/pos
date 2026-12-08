<template>
  <div class="px-5 py-3.5 flex items-center gap-4">
    <span class="text-sm num text-zinc-500 w-11">{{ time }}</span>
    <Badge :tone="isIncome ? 'emerald' : 'rose'">{{ isIncome ? 'Ingreso' : 'Egreso' }}</Badge>
    <div class="flex-1 min-w-0">
      <div class="text-sm truncate">{{ movement.note || movement.categoryName }}</div>
      <div class="text-xs text-zinc-500">{{ movement.categoryName }}</div>
    </div>
    <span
      :class="[
        'num text-sm font-medium whitespace-nowrap',
        isIncome ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400',
      ]"
    >
      {{ isIncome ? '+' : '-' }}{{ money(movement.amount) }}
    </span>
  </div>
</template>

<script>
import { formatMoney } from '../../utils/money'
import { formatTime } from '../../utils/format'
import Badge from '../base/Badge.vue'

export default {
  name: 'MovementRow',
  components: { Badge },
  props: {
    movement: { type: Object, required: true },
  },
  computed: {
    time() {
      return formatTime(this.movement.createdAt)
    },
    isIncome() {
      return this.movement.type === 'in'
    },
  },
  methods: {
    money: formatMoney,
  },
}
</script>
