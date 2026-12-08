<template>
  <div
    class="grid gap-1 p-1 rounded-lg bg-zinc-100 dark:bg-zinc-800"
    :style="{ gridTemplateColumns: `repeat(${options.length}, minmax(0, 1fr))` }"
    role="radiogroup"
  >
    <button
      v-for="opt in options"
      :key="opt.value"
      type="button"
      role="radio"
      :aria-checked="opt.value === modelValue"
      :class="['h-9 rounded-md text-sm transition', opt.value === modelValue ? activeClass : idleClass]"
      @click="$emit('update:modelValue', opt.value)"
    >
      {{ opt.label }}
    </button>
  </div>
</template>

<script>
export default {
  name: 'SegmentedControl',
  props: {
    modelValue: { type: String, required: true },
    /** [{ value, label }] */
    options: { type: Array, required: true },
  },
  emits: ['update:modelValue'],
  data() {
    return {
      activeClass: 'bg-white dark:bg-zinc-900 shadow-sm font-medium text-zinc-900 dark:text-zinc-100',
      idleClass: 'text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-200',
    }
  },
}
</script>
