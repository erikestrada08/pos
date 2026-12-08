<template>
  <div class="grid grid-cols-4 gap-2" role="radiogroup" aria-label="Medio de pago">
    <button
      v-for="method in methods"
      :key="method.value"
      type="button"
      role="radio"
      :aria-checked="method.value === modelValue"
      :class="[
        'h-16 rounded-lg border text-xs flex flex-col items-center justify-center gap-1.5 transition',
        method.value === modelValue
          ? 'border-emerald-500 bg-emerald-50 text-emerald-700 dark:bg-emerald-500/10 dark:text-emerald-400 font-medium'
          : 'border-zinc-200 dark:border-zinc-700 text-zinc-600 dark:text-zinc-400 hover:bg-zinc-50 dark:hover:bg-zinc-800',
      ]"
      @click="$emit('update:modelValue', method.value)"
    >
      <AppIcon :name="method.icon" size="w-5 h-5" />
      {{ method.label }}
    </button>
  </div>
</template>

<script>
import AppIcon from '../base/AppIcon.vue'
import { PAYMENT_METHOD_LABELS } from '../../utils/format'

export default {
  name: 'PaymentMethodPicker',
  components: { AppIcon },
  props: {
    modelValue: { type: String, required: true },
  },
  emits: ['update:modelValue'],
  data() {
    return {
      methods: [
        { value: 'cash', label: PAYMENT_METHOD_LABELS.cash, icon: 'cash' },
        { value: 'card', label: PAYMENT_METHOD_LABELS.card, icon: 'card' },
        { value: 'transfer', label: PAYMENT_METHOD_LABELS.transfer, icon: 'bank' },
        { value: 'mixed', label: PAYMENT_METHOD_LABELS.mixed, icon: 'split' },
      ],
    }
  },
}
</script>
