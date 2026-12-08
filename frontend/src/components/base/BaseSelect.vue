<template>
  <select
    :value="modelValue"
    :disabled="disabled"
    :class="['w-full', inputClass, heightClass]"
    @change="$emit('update:modelValue', $event.target.value)"
  >
    <option v-for="opt in normalized" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
  </select>
</template>

<script>
import { INPUT, INPUT_HEIGHTS } from '../../utils/styles'

export default {
  name: 'BaseSelect',
  props: {
    modelValue: { type: [String, Number], default: '' },
    /** Lista de strings o de { value, label } */
    options: { type: Array, default: () => [] },
    size: { type: String, default: 'md' },
    disabled: { type: Boolean, default: false },
  },
  emits: ['update:modelValue'],
  data() {
    return { inputClass: INPUT }
  },
  computed: {
    heightClass() {
      return INPUT_HEIGHTS[this.size]
    },
    normalized() {
      return this.options.map((option) => (typeof option === 'object' ? option : { value: option, label: option }))
    },
  },
}
</script>
