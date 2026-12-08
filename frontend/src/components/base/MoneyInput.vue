<template>
  <input
    ref="input"
    :value="display"
    inputmode="numeric"
    autocomplete="off"
    :placeholder="placeholder"
    :disabled="disabled"
    :class="[inputClass, heightClass, alignClass, width, 'num']"
    @input="onInput"
  />
</template>

<script>
import { INPUT, INPUT_HEIGHTS } from '../../utils/styles'
import { formatMoney, parseMoney } from '../../utils/money'

const ALIGN = { left: 'text-left', right: 'text-right', center: 'text-center' }

/** Muestra "$42.000" mientras se escribe y emite el entero 42000. */
export default {
  name: 'MoneyInput',
  props: {
    modelValue: { type: Number, default: 0 },
    placeholder: { type: String, default: '$0' },
    size: { type: String, default: 'md' },
    align: { type: String, default: 'left' },
    width: { type: String, default: 'w-full' },
    disabled: { type: Boolean, default: false },
  },
  emits: ['update:modelValue'],
  data() {
    return { inputClass: INPUT }
  },
  computed: {
    display() {
      return this.modelValue ? formatMoney(this.modelValue) : ''
    },
    heightClass() {
      return INPUT_HEIGHTS[this.size]
    },
    alignClass() {
      return ALIGN[this.align]
    },
  },
  methods: {
    onInput(event) {
      const value = parseMoney(event.target.value)
      event.target.value = value ? formatMoney(value) : ''
      this.$emit('update:modelValue', value)
    },
    focus() {
      this.$refs.input.focus()
    },
    select() {
      this.$refs.input.focus()
      this.$refs.input.select()
    },
  },
}
</script>
