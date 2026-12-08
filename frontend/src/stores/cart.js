import { defineStore } from 'pinia'
import { getNextInvoiceNumber, suggestProducts, createSale, listTransferPlatforms } from '../services/backend'

/**
 * Cart of the sale in progress. Each line keeps a copy of the product
 * (name, price, icon) from the moment it was added.
 */
export const useCartStore = defineStore('cart', {
  state: () => ({
    items: [], // [{ productId, name, shortName, price, icon, tone, imagePath, quantity }]
    invoiceNumber: '', // next invoice, e.g. "FAC-00985"
    suggestions: [],
    transferPlatforms: [],
  }),

  getters: {
    total: (state) => state.items.reduce((sum, item) => sum + item.price * item.quantity, 0),
    units: (state) => state.items.reduce((sum, item) => sum + item.quantity, 0),
    isEmpty: (state) => state.items.length === 0,
    quantityOf: (state) => (productId) => state.items.find((item) => item.productId === productId)?.quantity || 0,
  },

  actions: {
    async loadInvoiceNumber() {
      this.invoiceNumber = await getNextInvoiceNumber()
    },

    async loadPaymentOptions() {
      if (!this.transferPlatforms.length) this.transferPlatforms = await listTransferPlatforms()
    },

    add(product) {
      const existingItem = this.items.find((item) => item.productId === product.id)
      if (existingItem) {
        existingItem.quantity++
      } else {
        const { id, name, shortName, price, icon, tone, imagePath } = product
        this.items.push({ productId: id, name, shortName, price, icon, tone, imagePath, quantity: 1 })
      }
      this.refreshSuggestions()
    },

    /** Quantity 0 removes the line. */
    setQuantity(productId, quantity) {
      if (quantity <= 0) return this.remove(productId)
      const item = this.items.find((candidate) => candidate.productId === productId)
      if (item) item.quantity = quantity
    },

    remove(productId) {
      this.items = this.items.filter((item) => item.productId !== productId)
      this.refreshSuggestions()
    },

    clear() {
      this.items = []
      this.suggestions = []
    },

    async refreshSuggestions() {
      const productIds = this.items.map((item) => item.productId)
      this.suggestions = productIds.length ? await suggestProducts(productIds) : []
    },

    /**
     * Records the sale and leaves the cart ready for the next one.
     * payment: { paymentMethod, payments: { cash, card, transfer }, cashReceived, paymentReference, transferPlatform }
     * The backend computes the change from cashReceived and returns it as changeGiven.
     */
    async checkout(payment) {
      const createdSale = await createSale({
        items: this.items.map((item) => ({ productId: item.productId, quantity: item.quantity })),
        ...payment,
      })
      this.clear()
      this.invoiceNumber = createdSale.nextInvoiceNumber
      return createdSale
    },
  },
})
