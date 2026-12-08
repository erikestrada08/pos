<template>
  <button
    type="button"
    :class="[
      'relative text-left bg-white dark:bg-zinc-900 border rounded-xl p-2.5 transition hover:border-emerald-500/60 hover:shadow-sm',
      'active:scale-[.98] focus:outline-none focus-visible:ring-2 focus-visible:ring-emerald-500/50',
      quantity ? 'border-emerald-500/60' : 'border-zinc-200 dark:border-zinc-800',
    ]"
    @click="add(product)"
  >
    <div :class="['aspect-[4/3] rounded-lg grid place-items-center overflow-hidden', tone]">
      <img v-if="product.imagePath" :src="product.imagePath" :alt="product.name" class="w-full h-full object-cover" />
      <AppIcon v-else :name="product.icon" size="w-9 h-9" />
    </div>
    <div class="mt-2.5 px-0.5 text-sm font-medium leading-snug line-clamp-2 min-h-[2.5rem]">{{ product.name }}</div>
    <div class="px-0.5 pb-0.5 num font-semibold">{{ price }}</div>
    <span
      v-if="quantity"
      class="absolute top-1.5 right-1.5 min-w-[24px] h-6 px-1.5 rounded-full bg-emerald-600 text-white text-xs font-semibold grid place-items-center num"
    >
      {{ quantity }}
    </span>
  </button>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useCartStore } from '../../stores/cart'
import { formatMoney } from '../../utils/money'
import { toneClass } from '../../utils/format'
import AppIcon from '../base/AppIcon.vue'

export default {
  name: 'ProductCard',
  components: { AppIcon },
  props: {
    product: { type: Object, required: true },
  },
  computed: {
    ...mapState(useCartStore, ['quantityOf']),
    quantity() {
      return this.quantityOf(this.product.id)
    },
    price() {
      return formatMoney(this.product.price)
    },
    tone() {
      return toneClass(this.product.tone)
    },
  },
  methods: {
    ...mapActions(useCartStore, ['add']),
  },
}
</script>
