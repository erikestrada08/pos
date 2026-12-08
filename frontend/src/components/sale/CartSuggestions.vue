<template>
  <div v-if="suggestions.length" class="px-4 py-3 border-t border-zinc-200 dark:border-zinc-800">
    <div class="flex items-center gap-1.5 text-xs font-medium text-zinc-500 dark:text-zinc-400 mb-2">
      <AppIcon name="bulb" size="w-3.5 h-3.5" />
      Sugerencias
    </div>
    <div class="flex flex-wrap gap-2">
      <Pill v-for="product in suggestions" :key="product.id" variant="dashed" size="sm" @click="add(product)">
        <AppIcon name="plus" size="w-3 h-3" />
        {{ product.shortName }}
        <span class="num text-zinc-400">{{ compact(product.price) }}</span>
      </Pill>
    </div>
  </div>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useCartStore } from '../../stores/cart'
import { formatCompact } from '../../utils/money'
import AppIcon from '../base/AppIcon.vue'
import Pill from '../base/Pill.vue'

export default {
  name: 'CartSuggestions',
  components: { AppIcon, Pill },
  computed: {
    ...mapState(useCartStore, ['suggestions']),
  },
  methods: {
    ...mapActions(useCartStore, ['add']),
    compact: formatCompact,
  },
}
</script>
