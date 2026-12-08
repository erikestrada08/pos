<template>
  <div class="px-4 py-3 flex items-center gap-3 border-b border-zinc-100 dark:border-zinc-800/70">
    <div :class="['w-9 h-9 rounded-md grid place-items-center', tone]">
      <AppIcon :name="item.icon" />
    </div>
    <div class="flex-1 min-w-0">
      <div class="text-sm truncate">{{ item.name }}</div>
      <div class="text-xs text-zinc-500 num">{{ money(item.price) }} c/u</div>
    </div>
    <QtyStepper :model-value="item.quantity" @update:model-value="setQuantity(item.productId, $event)" />
    <div class="w-[68px] text-right text-sm font-medium num">{{ money(item.price * item.quantity) }}</div>
    <button
      type="button"
      class="w-7 h-7 -mr-1 grid place-items-center rounded-md text-zinc-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-500/10"
      aria-label="Quitar"
      @click="remove(item.productId)"
    >
      <AppIcon name="x" />
    </button>
  </div>
</template>

<script>
import { mapActions } from 'pinia'
import { useCartStore } from '../../stores/cart'
import { formatMoney } from '../../utils/money'
import { toneClass } from '../../utils/format'
import AppIcon from '../base/AppIcon.vue'
import QtyStepper from '../base/QtyStepper.vue'

export default {
  name: 'CartItem',
  components: { AppIcon, QtyStepper },
  props: {
    item: { type: Object, required: true },
  },
  computed: {
    tone() {
      return toneClass(this.item.tone)
    },
  },
  methods: {
    ...mapActions(useCartStore, ['setQuantity', 'remove']),
    money: formatMoney,
  },
}
</script>
