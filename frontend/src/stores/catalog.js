import { defineStore } from 'pinia'
import { listProducts, listCategories } from '../services/backend'

/** Products and categories, plus the active filter (search text and category). */
export const useCatalogStore = defineStore('catalog', {
  state: () => ({
    products: [],
    categories: [], // [{ id, name }]
    query: '',
    selectedCategoryId: null, // null = all categories
    loaded: false,
  }),

  getters: {
    filteredProducts(state) {
      const searchText = state.query.trim().toLowerCase()
      return state.products.filter(
        (product) =>
          (state.selectedCategoryId === null || product.categoryId === state.selectedCategoryId) &&
          (!searchText || product.name.toLowerCase().includes(searchText) || product.barcode.includes(searchText)),
      )
    },

    findByBarcode: (state) => (barcode) => state.products.find((product) => product.barcode === String(barcode).trim()),
  },

  actions: {
    async load() {
      const [products, categories] = await Promise.all([listProducts(), listCategories()])
      this.products = products
      this.categories = categories
      this.loaded = true
    },

    setQuery(query) {
      this.query = query
    },

    selectCategory(categoryId) {
      this.selectedCategoryId = categoryId
    },
  },
})
