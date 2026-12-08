<template>
  <BaseInput
    ref="input"
    :model-value="query"
    icon="search"
    size="lg"
    placeholder="Buscar producto por nombre o código de barras"
    :disabled="!isOpen"
    @update:model-value="setQuery"
    @enter="addByCode"
  >
    <template #trailing><Kbd>F2</Kbd></template>
  </BaseInput>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useCatalogStore } from '../../stores/catalog'
import { useCartStore } from '../../stores/cart'
import { useShiftStore } from '../../stores/shift'
import { useUiStore } from '../../stores/ui'
import BaseInput from '../base/BaseInput.vue'
import Kbd from '../base/Kbd.vue'

/** Búsqueda por nombre o código. Enter con un código exacto agrega el producto (lector de barras). */
export default {
  name: 'ProductSearch',
  components: { BaseInput, Kbd },
  computed: {
    ...mapState(useCatalogStore, ['query', 'findByBarcode']),
    ...mapState(useShiftStore, ['isOpen']),
    ...mapState(useUiStore, ['searchFocusRequest']),
  },
  watch: {
    searchFocusRequest() {
      this.focus()
    },
    isOpen(open) {
      if (open) this.$nextTick(this.focus)
    },
  },
  mounted() {
    if (this.isOpen) this.focus()
  },
  methods: {
    ...mapActions(useCatalogStore, ['setQuery']),
    ...mapActions(useCartStore, ['add']),
    focus() {
      if (this.isOpen) this.$refs.input.select()
    },
    addByCode() {
      const product = this.findByBarcode(this.query)
      if (product) {
        this.add(product)
        this.setQuery('')
      }
    },
  },
}
</script>
