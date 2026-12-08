<template>
  <div :class="['px-5 py-3 flex items-center gap-4', availableQuantity ? '' : 'opacity-50']">
    <button
      type="button"
      role="checkbox"
      :aria-checked="quantity > 0"
      :disabled="!availableQuantity"
      :class="[
        'w-5 h-5 rounded border grid place-items-center',
        quantity ? 'bg-emerald-600 border-emerald-600 text-white' : 'border-zinc-300 dark:border-zinc-600',
      ]"
      :aria-label="`Seleccionar ${item.productName}`"
      @click="$emit('toggle')"
    >
      <AppIcon v-if="quantity" name="check" size="w-3.5 h-3.5" />
    </button>
    <div :class="['w-9 h-9 rounded-md grid place-items-center', tone]">
      <AppIcon :name="item.icon" />
    </div>
    <div class="flex-1 min-w-0">
      <div class="text-sm truncate">{{ item.productName }}</div>
      <div class="text-xs text-zinc-500">
        Comprado: {{ item.quantity }}<template v-if="item.returnedQuantity"> · Ya devuelto: {{ item.returnedQuantity }}</template>
        · {{ money(item.unitPrice) }} c/u
      </div>
    </div>
    <div v-if="availableQuantity" class="flex items-center gap-2">
      <span class="text-xs text-zinc-500 hidden sm:inline">Devolver</span>
      <QtyStepper
        :model-value="quantity"
        :max="availableQuantity"
        size="md"
        @update:model-value="$emit('update:quantity', $event)"
      />
    </div>
    <Badge v-else>Devuelto</Badge>
    <span class="w-20 text-right num text-sm font-medium">{{ money(quantity * item.unitPrice) }}</span>
  </div>
</template>

<script>
import { formatMoney } from '../../utils/money'
import { toneClass } from '../../utils/format'
import AppIcon from '../base/AppIcon.vue'
import Badge from '../base/Badge.vue'
import QtyStepper from '../base/QtyStepper.vue'

/** Sale item of the invoice: bought, already returned and how many units to return. */
export default {
  name: 'ReturnItemRow',
  components: { AppIcon, Badge, QtyStepper },
  props: {
    item: { type: Object, required: true },
    quantity: { type: Number, default: 0 },
  },
  emits: ['toggle', 'update:quantity'],
  computed: {
    availableQuantity() {
      return this.item.quantity - this.item.returnedQuantity
    },
    tone() {
      return toneClass(this.item.tone)
    },
  },
  methods: {
    money: formatMoney,
  },
}
</script>
