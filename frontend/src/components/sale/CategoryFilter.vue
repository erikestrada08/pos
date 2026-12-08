<template>
  <div
    class="px-4 py-3 border-t border-zinc-200 dark:border-zinc-800 flex items-center gap-2 overflow-x-auto bg-white dark:bg-zinc-900"
  >
    <span class="text-xs font-medium text-zinc-500 dark:text-zinc-400 mr-1">Categorías</span>
    <Pill :active="selectedCategoryId === null" :disabled="disabled" @click="selectCategory(null)">Todas</Pill>
    <Pill
      v-for="category in categories"
      :key="category.id"
      :active="category.id === selectedCategoryId"
      :disabled="disabled"
      @click="selectCategory(category.id)"
    >
      {{ category.name }}
    </Pill>
  </div>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useCatalogStore } from '../../stores/catalog'
import Pill from '../base/Pill.vue'

export default {
  name: 'CategoryFilter',
  components: { Pill },
  props: {
    disabled: { type: Boolean, default: false },
  },
  computed: {
    ...mapState(useCatalogStore, ['categories', 'selectedCategoryId']),
  },
  methods: {
    ...mapActions(useCatalogStore, ['selectCategory']),
  },
}
</script>
