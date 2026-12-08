<template>
  <div class="flex items-center rounded-lg border border-zinc-200 dark:border-zinc-800">
    <button
      type="button"
      :class="[btnSize, btnClass]"
      :disabled="modelValue <= min"
      aria-label="Restar"
      @click="change(-1)"
    >
      <AppIcon name="minus" size="w-3.5 h-3.5" />
    </button>
    <span class="w-6 text-center text-sm num">{{ modelValue }}</span>
    <button
      type="button"
      :class="[btnSize, btnClass]"
      :disabled="modelValue >= max"
      aria-label="Sumar"
      @click="change(1)"
    >
      <AppIcon name="plus" size="w-3.5 h-3.5" />
    </button>
  </div>
</template>

<script>
import AppIcon from './AppIcon.vue'

export default {
  name: 'QtyStepper',
  components: { AppIcon },
  props: {
    modelValue: { type: Number, required: true },
    min: { type: Number, default: 0 },
    max: { type: Number, default: Infinity },
    size: { type: String, default: 'sm' },
  },
  emits: ['update:modelValue'],
  data() {
    return {
      btnClass:
        'grid place-items-center text-zinc-500 hover:text-zinc-900 dark:hover:text-white disabled:opacity-30 disabled:pointer-events-none',
    }
  },
  computed: {
    btnSize() {
      return this.size === 'md' ? 'w-8 h-8' : 'w-7 h-7'
    },
  },
  methods: {
    change(delta) {
      const next = Math.min(this.max, Math.max(this.min, this.modelValue + delta))
      if (next !== this.modelValue) this.$emit('update:modelValue', next)
    },
  },
}
</script>
