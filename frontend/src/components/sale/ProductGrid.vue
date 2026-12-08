<template>
  <div
    class="absolute inset-0 overflow-y-auto px-4 pb-4 grid grid-cols-[repeat(auto-fill,minmax(150px,1fr))] gap-3 content-start"
  >
    <ProductCard v-for="product in products" :key="product.id" :product="product" />
    <div v-if="!products.length" class="col-span-full py-16 text-center text-sm text-zinc-500">
      <template v-if="query">Sin resultados para “{{ query }}”</template>
      <template v-else>No hay productos en esta categoría</template>
    </div>
  </div>
</template>

<script>
import ProductCard from './ProductCard.vue'

/** Recibe la lista ya filtrada y pinta las tarjetas. */
export default {
  name: 'ProductGrid',
  components: { ProductCard },
  props: {
    products: { type: Array, required: true },
    query: { type: String, default: '' },
  },
}
</script>
