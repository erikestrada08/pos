<template>
  <div class="space-y-4">
    <label v-for="row in rows" :key="row.key" class="flex items-center gap-3">
      <span class="w-32 shrink-0 flex items-center gap-2 text-sm text-zinc-600 dark:text-zinc-300">
        <AppIcon :name="row.icon" size="w-4 h-4 text-zinc-400" />
        {{ row.label }}
      </span>
      <MoneyInput :model-value="modelValue[row.key]" @update:model-value="update(row.key, $event)" />
    </label>
    <div class="flex justify-between items-baseline pt-3 border-t border-zinc-200 dark:border-zinc-800">
      <span class="text-sm text-zinc-500">{{ missing ? 'Falta' : 'Cambio' }}</span>
      <span :class="['num text-2xl font-semibold', resultClass]">{{ money(missing || change) }}</span>
    </div>
  </div>
</template>

<script>
import { formatMoney } from '../../utils/money'
import { PAYMENT_METHOD_LABELS } from '../../utils/format'
import AppIcon from '../base/AppIcon.vue'
import MoneyInput from '../base/MoneyInput.vue'

/** Reparte el total entre efectivo, datáfono y transferencia. */
export default {
  name: 'MixedPayment',
  components: { AppIcon, MoneyInput },
  props: {
    /** { cash, card, transfer } */
    modelValue: { type: Object, required: true },
    change: { type: Number, default: 0 },
    missing: { type: Number, default: 0 },
  },
  emits: ['update:modelValue'],
  data() {
    return {
      rows: [
        { key: 'cash', label: PAYMENT_METHOD_LABELS.cash, icon: 'cash' },
        { key: 'card', label: PAYMENT_METHOD_LABELS.card, icon: 'card' },
        { key: 'transfer', label: PAYMENT_METHOD_LABELS.transfer, icon: 'bank' },
      ],
    }
  },
  computed: {
    resultClass() {
      if (this.missing) return 'text-rose-600'
      return this.change ? 'text-emerald-600 dark:text-emerald-400' : ''
    },
  },
  methods: {
    money: formatMoney,
    update(paymentMethod, amount) {
      this.$emit('update:modelValue', { ...this.modelValue, [paymentMethod]: amount })
    },
  },
}
</script>
