<template>
  <div class="space-y-4">
    <label class="block">
      <span class="text-xs font-medium text-zinc-500 dark:text-zinc-400">Plataforma</span>
      <BaseSelect
        :model-value="platform"
        :options="platforms"
        class="mt-1"
        @update:model-value="$emit('update:platform', $event)"
      />
    </label>
    <label class="block">
      <span class="text-xs font-medium text-zinc-500 dark:text-zinc-400">Referencia (opcional)</span>
      <BaseInput
        :model-value="reference"
        class="mt-1"
        placeholder="Últimos dígitos o comprobante"
        @update:model-value="$emit('update:reference', $event)"
      />
    </label>
  </div>
</template>

<script>
import BaseInput from '../base/BaseInput.vue'
import BaseSelect from '../base/BaseSelect.vue'

export default {
  name: 'TransferPayment',
  components: { BaseInput, BaseSelect },
  props: {
    platform: { type: String, default: '' },
    reference: { type: String, default: '' },
    platforms: { type: Array, default: () => [] },
  },
  emits: ['update:platform', 'update:reference'],
}
</script>
