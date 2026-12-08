import { defineStore } from 'pinia'
import {
  findInvoice,
  listRecentInvoices,
  listSaleReturns,
  listReturnReasons,
  getReturnPolicy,
  createSaleReturn,
} from '../services/backend'

const RECENT_INVOICES_LIMIT = 5
const defaultDetails = () => ({ reason: '', itemCondition: 'waste', refundMethod: 'cash' })

/** Return in progress (searched invoice and selection) and the returns of the shift. */
export const useReturnsStore = defineStore('returns', {
  state: () => ({
    query: '', // last searched text
    invoice: null, // invoice found
    quantityBySaleItemId: {}, // units to return per sale item
    details: defaultDetails(),
    list: [], // returns of the shift
    recentInvoices: [], // [{ invoiceNumber, createdAt }]
    reasons: [],
    returnWindowDays: null, // days after the sale when a return is still accepted (from the backend)
  }),

  getters: {
    notFound: (state) => Boolean(state.query) && !state.invoice,
    isInvoiceReturnable: (state) => Boolean(state.invoice?.isReturnable),
    selectedUnits: (state) => Object.values(state.quantityBySaleItemId).reduce((sum, quantity) => sum + quantity, 0),
    totalToRefund(state) {
      if (!state.invoice) return 0
      return state.invoice.items.reduce(
        (sum, item) => sum + (state.quantityBySaleItemId[item.id] || 0) * item.unitPrice,
        0,
      )
    },
  },

  actions: {
    async load() {
      const [recentInvoices, list, reasons, policy] = await Promise.all([
        listRecentInvoices(RECENT_INVOICES_LIMIT),
        listSaleReturns(),
        listReturnReasons(),
        getReturnPolicy(),
      ])
      this.recentInvoices = recentInvoices
      this.list = list
      this.reasons = reasons
      this.returnWindowDays = policy.windowDays
      if (!this.details.reason) this.details.reason = reasons[0] || ''
    },

    async search(searchText) {
      const trimmedText = String(searchText || '').trim()
      if (!trimmedText) return
      this.invoice = await findInvoice(trimmedText)
      this.query = this.invoice ? this.invoice.invoiceNumber : trimmedText.toUpperCase()
      this.quantityBySaleItemId = {}
    },

    toggleItem(saleItem) {
      if (!this.isInvoiceReturnable) return
      const currentQuantity = this.quantityBySaleItemId[saleItem.id] || 0
      const availableQuantity = saleItem.quantity - saleItem.returnedQuantity
      this.quantityBySaleItemId = {
        ...this.quantityBySaleItemId,
        [saleItem.id]: currentQuantity ? 0 : Math.min(1, availableQuantity),
      }
    },

    setQuantity(saleItem, quantity) {
      if (!this.isInvoiceReturnable) return
      const availableQuantity = saleItem.quantity - saleItem.returnedQuantity
      const boundedQuantity = Math.max(0, Math.min(availableQuantity, quantity))
      this.quantityBySaleItemId = { ...this.quantityBySaleItemId, [saleItem.id]: boundedQuantity }
    },

    setDetail(field, value) {
      this.details[field] = value
    },

    async confirm() {
      const items = Object.entries(this.quantityBySaleItemId)
        .filter(([, quantity]) => quantity > 0)
        .map(([saleItemId, quantity]) => ({ saleItemId: Number(saleItemId), quantity }))
      const saleReturn = await createSaleReturn({ items, ...this.details })
      this.list.push(saleReturn)
      await this.search(this.invoice.invoiceNumber)
      return saleReturn
    },

    /** Clears the return in progress (when a new shift opens). */
    reset() {
      this.query = ''
      this.invoice = null
      this.quantityBySaleItemId = {}
      this.details = { ...defaultDetails(), reason: this.reasons[0] || '' }
    },
  },
})
