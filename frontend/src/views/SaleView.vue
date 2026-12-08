<template>
  <SaleLayout>
    <div class="p-4 pb-3">
      <ProductSearch />
    </div>
    <div :class="['relative flex-1 min-h-0', isOpen ? '' : 'opacity-30 pointer-events-none select-none']">
      <ProductGrid :products="filteredProducts" :query="query" />
    </div>
    <CategoryFilter :disabled="!isOpen" />

    <template #aside>
      <CartPanel v-if="isOpen" />
      <ClosedRegisterPanel v-else-if="loaded" />
    </template>
  </SaleLayout>
</template>

<script>
import { mapState } from 'pinia'
import { useCatalogStore } from '../stores/catalog'
import { useShiftStore } from '../stores/shift'
import SaleLayout from '../layouts/SaleLayout.vue'
import ProductSearch from '../components/sale/ProductSearch.vue'
import ProductGrid from '../components/sale/ProductGrid.vue'
import CategoryFilter from '../components/sale/CategoryFilter.vue'
import CartPanel from '../components/sale/CartPanel.vue'
import ClosedRegisterPanel from '../components/sale/ClosedRegisterPanel.vue'

export default {
  name: 'SaleView',
  components: { SaleLayout, ProductSearch, ProductGrid, CategoryFilter, CartPanel, ClosedRegisterPanel },
  computed: {
    ...mapState(useCatalogStore, ['filteredProducts', 'query']),
    ...mapState(useShiftStore, ['isOpen', 'loaded']),
  },
}
</script>
