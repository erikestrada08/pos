<template>
  <div class="relative flex w-full gap-3" @click="focus">
    <span
      v-for="position in boxPositions"
      :key="position"
      :class="[
        'flex-1 min-w-0 h-14 grid place-items-center rounded-lg border text-xl transition',
        'bg-white dark:bg-zinc-950',
        isActiveBox(position)
          ? 'border-emerald-500 ring-2 ring-emerald-500/30'
          : 'border-zinc-200 dark:border-zinc-700',
        disabled ? 'opacity-50' : '',
      ]"
      aria-hidden="true"
    >
      <span v-if="position < modelValue.length" class="w-2.5 h-2.5 rounded-full bg-zinc-900 dark:bg-white"></span>
    </span>
    <input
      ref="input"
      :value="modelValue"
      :maxlength="length"
      :disabled="disabled"
      :aria-label="label"
      type="password"
      inputmode="numeric"
      autocomplete="off"
      class="absolute inset-0 w-full h-full opacity-0 cursor-pointer"
      @input="onInput"
      @focus="isFocused = true"
      @blur="isFocused = false"
    />
  </div>
</template>

<script>
const NON_DIGITS = /\D/g

/**
 * PIN numérico en casillas. Hay un solo <input> real (invisible, encima de las
 * casillas) que solo deja pasar dígitos y como mucho `length`.
 */
export default {
  name: 'PinInput',
  props: {
    modelValue: { type: String, default: '' },
    length: { type: Number, default: 4 },
    label: { type: String, default: 'PIN' },
    disabled: { type: Boolean, default: false },
  },
  emits: ['update:modelValue', 'complete'],
  data() {
    return { isFocused: false }
  },
  computed: {
    boxPositions() {
      return [...Array(this.length).keys()]
    },
  },
  methods: {
    isActiveBox(position) {
      const activePosition = Math.min(this.modelValue.length, this.length - 1)
      return this.isFocused && position === activePosition
    },
    onInput(event) {
      const digits = event.target.value.replace(NON_DIGITS, '').slice(0, this.length)
      if (event.target.value !== digits) event.target.value = digits
      this.$emit('update:modelValue', digits)
      if (digits.length === this.length) this.$emit('complete', digits)
    },
    focus() {
      this.$refs.input.focus()
    },
  },
}
</script>
