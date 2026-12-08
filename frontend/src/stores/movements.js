import { defineStore } from 'pinia'
import { listCashMovements, listCashMovementCategories, createCashMovement } from '../services/backend'

/** Cash in and cash out of the shift. */
export const useMovementsStore = defineStore('movements', {
  state: () => ({
    list: [],
    categories: [], // [{ id, type: 'in' | 'out', name }]
  }),

  getters: {
    newestFirst: (state) => [...state.list].reverse(),
    totalIn: (state) => state.list.filter((movement) => movement.type === 'in').reduce((sum, movement) => sum + movement.amount, 0),
    totalOut: (state) => state.list.filter((movement) => movement.type === 'out').reduce((sum, movement) => sum + movement.amount, 0),
    categoriesOfType: (state) => (type) => state.categories.filter((category) => category.type === type),
  },

  actions: {
    async load() {
      const [list, categories] = await Promise.all([listCashMovements(), listCashMovementCategories()])
      this.list = list
      this.categories = categories
    },

    async register({ categoryId, amount, note }) {
      const cashMovement = await createCashMovement({ categoryId, amount, note })
      this.list.push(cashMovement)
      return cashMovement
    },
  },
})
