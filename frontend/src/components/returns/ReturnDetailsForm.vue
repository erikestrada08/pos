<template>
  <div class="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-xl p-5 space-y-4">
    <h3 class="text-sm font-semibold">Detalle de la devolución</h3>
    <label class="block">
      <span :class="label">Motivo</span>
      <BaseSelect
        :model-value="details.reason"
        :options="reasons"
        class="mt-1"
        @update:model-value="setDetail('reason', $event)"
      />
    </label>
    <div>
      <span :class="label">Estado del producto</span>
      <SegmentedControl
        :model-value="details.itemCondition"
        :options="conditionOptions"
        class="mt-1"
        @update:model-value="setDetail('itemCondition', $event)"
      />
    </div>
    <label class="block">
      <span :class="label">Medio de reembolso</span>
      <BaseSelect
        :model-value="details.refundMethod"
        :options="refundOptions"
        class="mt-1"
        @update:model-value="setDetail('refundMethod', $event)"
      />
    </label>
  </div>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useReturnsStore } from '../../stores/returns'
import { LABEL } from '../../utils/styles'
import BaseSelect from '../base/BaseSelect.vue'
import SegmentedControl from '../base/SegmentedControl.vue'

export default {
  name: 'ReturnDetailsForm',
  components: { BaseSelect, SegmentedControl },
  data() {
    return {
      label: LABEL,
      conditionOptions: [
        { value: 'restock', label: 'Vuelve a stock' },
        { value: 'waste', label: 'Merma' },
      ],
      refundOptions: [
        { value: 'cash', label: 'Efectivo' },
        { value: 'card', label: 'Reverso datáfono' },
        { value: 'transfer', label: 'Transferencia' },
        { value: 'exchange', label: 'Reposición' },
      ],
    }
  },
  computed: {
    ...mapState(useReturnsStore, ['details', 'reasons']),
  },
  methods: {
    ...mapActions(useReturnsStore, ['setDetail']),
  },
}
</script>
