<template>
  <div class="h-full flex flex-col">
    <div class="h-14 shrink-0 px-4 flex items-center justify-between border-b border-zinc-200 dark:border-zinc-800">
      <div>
        <div class="text-sm font-semibold">Carrito de venta</div>
        <div class="text-xs text-zinc-500 num">{{ invoiceNumber }}</div>
      </div>
      <span class="text-xs text-zinc-500">{{ units }} {{ units === 1 ? 'artículo' : 'artículos' }}</span>
    </div>

    <div class="flex-1 min-h-0 overflow-y-auto">
      <template v-if="!isEmpty">
        <CartItem v-for="item in items" :key="item.productId" :item="item" />
      </template>
      <div v-else class="h-full grid place-items-center p-8 text-center">
        <div>
          <div class="mx-auto w-12 h-12 rounded-full bg-zinc-100 dark:bg-zinc-800 grid place-items-center text-zinc-400">
            <AppIcon name="bag" size="w-5 h-5" />
          </div>
          <p class="mt-3 text-sm font-medium">Carrito vacío</p>
          <p class="text-xs text-zinc-500 mt-0.5">Selecciona un producto o escanea su código</p>
        </div>
      </div>
    </div>

    <CartSuggestions />
    <CartTotals />

    <div class="p-4 pt-2 flex gap-2">
      <BaseButton
        size="xl"
        square
        icon="trash"
        :disabled="isEmpty"
        aria-label="Limpiar carrito"
        title="Limpiar carrito"
        @click="clearCart"
      />
      <BaseButton
        variant="primary"
        size="xl"
        icon="card"
        icon-size="w-5 h-5"
        class="flex-1"
        :disabled="isEmpty"
        @click="openModal('payment')"
      >
        Cobrar {{ totalText }}
        <Kbd inverse>F9</Kbd>
      </BaseButton>
    </div>
  </div>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useCartStore } from '../../stores/cart'
import { useUiStore } from '../../stores/ui'
import { formatMoney } from '../../utils/money'
import AppIcon from '../base/AppIcon.vue'
import BaseButton from '../base/BaseButton.vue'
import Kbd from '../base/Kbd.vue'
import CartItem from './CartItem.vue'
import CartSuggestions from './CartSuggestions.vue'
import CartTotals from './CartTotals.vue'

export default {
  name: 'CartPanel',
  components: { AppIcon, BaseButton, Kbd, CartItem, CartSuggestions, CartTotals },
  computed: {
    ...mapState(useCartStore, ['items', 'invoiceNumber', 'units', 'isEmpty', 'total']),
    totalText() {
      return formatMoney(this.total)
    },
  },
  methods: {
    ...mapActions(useCartStore, ['clear']),
    ...mapActions(useUiStore, ['openModal', 'showToast']),
    clearCart() {
      this.clear()
      this.showToast('Carrito limpio')
    },
  },
}
</script>
