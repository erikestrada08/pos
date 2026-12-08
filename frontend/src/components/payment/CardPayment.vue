<template>
  <div class="space-y-4">
    <div
      class="flex items-center gap-3 p-3 rounded-lg bg-zinc-50 dark:bg-zinc-800/50 text-sm text-zinc-600 dark:text-zinc-300"
    >
      <AppIcon name="card" size="w-5 h-5 text-zinc-400" />
      <span>Pasa la tarjeta por el datáfono por <b class="num">{{ money(total) }}</b></span>
    </div>
    <label class="block">
      <span class="text-xs font-medium text-zinc-500 dark:text-zinc-400">N.º de aprobación (opcional)</span>
      <BaseInput
        :model-value="modelValue"
        class="mt-1"
        placeholder="Ej: 482913"
        inputmode="numeric"
        @update:model-value="$emit('update:modelValue', $event)"
      />
    </label>
  </div>
</template>

<script>
import { formatMoney } from '../../utils/money'
import AppIcon from '../base/AppIcon.vue'
import BaseInput from '../base/BaseInput.vue'

export default {
  name: 'CardPayment',
  components: { AppIcon, BaseInput },
  props: {
    modelValue: { type: String, default: '' },
    total: { type: Number, required: true },
  },
  emits: ['update:modelValue'],
  methods: {
    money: formatMoney,
  },
}
</script>
