<template>
  <label class="relative block">
    <AppIcon
      v-if="icon"
      :name="icon"
      size="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none"
    />
    <input
      ref="input"
      :value="modelValue"
      :type="type"
      :placeholder="placeholder"
      :disabled="disabled"
      :inputmode="inputmode"
      autocomplete="off"
      :class="['w-full', inputClass, heightClass, icon ? 'pl-10' : '', $slots.trailing ? 'pr-12' : '', uppercase ? 'uppercase placeholder:normal-case' : '']"
      @input="$emit('update:modelValue', $event.target.value)"
      @keydown.enter="$emit('enter', $event)"
    />
    <span v-if="$slots.trailing" class="absolute right-3 top-1/2 -translate-y-1/2">
      <slot name="trailing" />
    </span>
  </label>
</template>

<script>
import AppIcon from './AppIcon.vue'
import { INPUT, INPUT_HEIGHTS } from '../../utils/styles'

export default {
  name: 'BaseInput',
  components: { AppIcon },
  props: {
    modelValue: { type: [String, Number], default: '' },
    placeholder: { type: String, default: '' },
    icon: { type: String, default: '' },
    size: { type: String, default: 'md' },
    type: { type: String, default: 'text' },
    inputmode: { type: String, default: undefined },
    disabled: { type: Boolean, default: false },
    uppercase: { type: Boolean, default: false },
  },
  emits: ['update:modelValue', 'enter'],
  data() {
    return { inputClass: INPUT }
  },
  computed: {
    heightClass() {
      return INPUT_HEIGHTS[this.size]
    },
  },
  methods: {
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
