<template>
  <div class="relative block">
    <AppIcon
      v-if="icon"
      :name="icon"
      size="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-400 pointer-events-none"
    />
    <input
      ref="input"
      :value="displayedValue"
      type="text"
      :placeholder="placeholder"
      :disabled="disabled"
      :inputmode="inputmode"
      autocomplete="off"
      spellcheck="false"
      :class="['w-full pr-12', inputClass, heightClass, icon ? 'pl-10' : '']"
      @beforeinput="handleBeforeInput"
      @paste="handlePaste"
      @keydown.enter="$emit('enter', $event)"
    />
    <button
      type="button"
      class="absolute right-2 top-1/2 -translate-y-1/2 rounded-md p-1.5 text-zinc-400 hover:text-zinc-600 focus-visible:outline-2 focus-visible:outline-emerald-500 disabled:opacity-50 dark:hover:text-zinc-200 touch-none select-none"
      :aria-label="revealLabel"
      :title="revealLabel"
      :aria-pressed="isRevealed ? 'true' : 'false'"
      :disabled="disabled"
      @pointerdown.prevent="reveal"
      @pointerup="conceal"
      @pointerleave="conceal"
      @pointercancel="conceal"
      @blur="conceal"
      @keydown.space.prevent="reveal"
      @keydown.enter.prevent="reveal"
      @keyup.space="conceal"
      @keyup.enter="conceal"
    >
      <AppIcon :name="isRevealed ? 'eyeOff' : 'eye'" size="w-4 h-4" />
    </button>
  </div>
</template>

<script>
import AppIcon from './AppIcon.vue'
import { INPUT, INPUT_HEIGHTS } from '../../utils/styles'
import { maskAllButLast } from '../../utils/format'

const INSERT_INPUT_TYPES = ['insertText', 'insertReplacementText', 'insertFromDrop']
const DELETE_LAST_INPUT_TYPE = 'deleteContentBackward'

/**
 * Campo que muestra su valor enmascarado salvo los últimos caracteres. El valor real vive en
 * modelValue; como el texto en pantalla no es el real, la edición se resuelve aquí: se escribe y
 * se borra siempre al final, y una selección se reemplaza completa. El botón de ojo muestra el valor
 * solo mientras se mantiene presionado.
 */
export default {
  name: 'MaskedInput',
  components: { AppIcon },
  props: {
    modelValue: { type: String, default: '' },
    placeholder: { type: String, default: '' },
    icon: { type: String, default: '' },
    size: { type: String, default: 'md' },
    inputmode: { type: String, default: undefined },
    disabled: { type: Boolean, default: false },
    visibleTailLength: { type: Number, default: 4 },
    maskCharacter: { type: String, default: '•' },
    allowedCharacter: { type: RegExp, default: () => /./ },
    revealLabel: { type: String, default: 'Mantén presionado para ver' },
  },
  emits: ['update:modelValue', 'enter'],
  data() {
    return { inputClass: INPUT, isRevealed: false }
  },
  computed: {
    heightClass() {
      return INPUT_HEIGHTS[this.size]
    },
    displayedValue() {
      if (this.isRevealed) return this.modelValue
      return maskAllButLast(this.modelValue, this.visibleTailLength, this.maskCharacter)
    },
  },
  methods: {
    focus() {
      this.$refs.input.focus()
    },

    reveal() {
      if (!this.disabled) this.isRevealed = true
    },

    conceal() {
      this.isRevealed = false
    },

    hasSelection() {
      const input = this.$refs.input
      return input.selectionStart !== input.selectionEnd
    },

    allowedPartOf(text) {
      return Array.from(text || '').filter((character) => this.allowedCharacter.test(character)).join('')
    },

    handleBeforeInput(event) {
      event.preventDefault()
      const baseValue = this.hasSelection() ? '' : this.modelValue
      if (INSERT_INPUT_TYPES.includes(event.inputType)) return this.update(baseValue + this.allowedPartOf(event.data))
      if (event.inputType === DELETE_LAST_INPUT_TYPE && baseValue) return this.update(baseValue.slice(0, -1))
      this.update('')
    },

    handlePaste(event) {
      event.preventDefault()
      const baseValue = this.hasSelection() ? '' : this.modelValue
      this.update(baseValue + this.allowedPartOf(event.clipboardData?.getData('text')))
    },

    update(value) {
      this.$emit('update:modelValue', value)
      this.$nextTick(() => this.moveCaretToEnd())
    },

    moveCaretToEnd() {
      const input = this.$refs.input
      if (!input || document.activeElement !== input) return
      const end = input.value.length
      input.setSelectionRange(end, end)
    },
  },
}
</script>
