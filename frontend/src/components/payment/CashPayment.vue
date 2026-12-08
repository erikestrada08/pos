<template>
  <div class="space-y-4">
    <label class="block">
      <span class="text-xs font-medium text-zinc-500 dark:text-zinc-400">Efectivo recibido</span>
      <MoneyInput
        :model-value="modelValue"
        size="xl"
        class="mt-1"
        @update:model-value="$emit('update:modelValue', $event)"
      />
    </label>
    <div class="grid grid-cols-4 gap-2">
      <BaseButton
        v-for="(amount, position) in quickAmounts"
        :key="amount"
        size="xs"
        class="num"
        @click="$emit('update:modelValue', amount)"
      >
        {{ position === 0 ? 'Exacto' : money(amount) }}
      </BaseButton>
    </div>
    <div class="flex justify-between items-baseline pt-3 border-t border-zinc-200 dark:border-zinc-800">
      <span class="text-sm text-zinc-500">{{ missing ? 'Falta' : 'Cambio' }}</span>
      <span :class="['num text-2xl font-semibold', resultClass]">{{ money(missing || change) }}</span>
    </div>
  </div>
</template>

<script>
import { formatMoney } from '../../utils/money'
import BaseButton from '../base/BaseButton.vue'
import MoneyInput from '../base/MoneyInput.vue'

/** Recibido, montos rápidos (exacto y redondeos a billetes) y cambio. */
export default {
  name: 'CashPayment',
  components: { BaseButton, MoneyInput },
  props: {
    modelValue: { type: Number, required: true },
    total: { type: Number, required: true },
    change: { type: Number, default: 0 },
    missing: { type: Number, default: 0 },
  },
  emits: ['update:modelValue'],
  computed: {
    quickAmounts() {
      const roundUpTo = (billValue) => Math.ceil(this.total / billValue) * billValue
      return [...new Set([this.total, roundUpTo(10000), roundUpTo(50000), roundUpTo(100000)])].slice(0, 4)
    },
    resultClass() {
      if (this.missing) return 'text-rose-600'
      return this.change ? 'text-emerald-600 dark:text-emerald-400' : ''
    },
  },
  methods: {
    money: formatMoney,
  },
}
</script>
