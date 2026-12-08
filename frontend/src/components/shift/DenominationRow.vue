<template>
  <div class="px-4 py-1.5 flex items-center gap-3">
    <span class="w-20 num text-sm font-medium">{{ money(denomination) }}</span>
    <span class="text-zinc-400 text-sm">×</span>
    <input
      :value="modelValue || ''"
      inputmode="numeric"
      autocomplete="off"
      placeholder="0"
      :aria-label="`Billetes de ${money(denomination)}`"
      :class="[inputClass, 'w-16 h-9 text-sm text-center num']"
      @input="onInput"
    />
    <span class="text-zinc-400 text-sm">=</span>
    <span class="flex-1 text-right num text-sm">{{ money(denomination * modelValue) }}</span>
  </div>
</template>

<script>
import { formatMoney } from '../../utils/money'
import { INPUT } from '../../utils/styles'

/** Billete × cantidad = subtotal */
export default {
  name: 'DenominationRow',
  props: {
    denomination: { type: Number, required: true },
    modelValue: { type: Number, default: 0 },
  },
  emits: ['update:modelValue'],
  data() {
    return { inputClass: INPUT }
  },
  methods: {
    money: formatMoney,
    onInput(event) {
      const digits = event.target.value.replace(/\D/g, '')
      event.target.value = digits
      this.$emit('update:modelValue', parseInt(digits, 10) || 0)
    },
  },
}
</script>
