import { defineStore } from 'pinia'
import {
  getRegisterStatus,
  listRegisters,
  listDenominations,
  openShift,
  closeShift,
} from '../services/backend'

/** Cash register shift: open or closed, totals, goal and the last closing audit. */
export const useShiftStore = defineStore('shift', {
  state: () => ({
    current: null, // open shift or null
    lastClosing: null, // audit of the last closing
    nextShiftId: null,
    suggestedOpeningFloat: 0,
    registers: [], // [{ id, name }]
    denominations: [],
    audit: null, // audit just produced, shown after closing
    loaded: false,
  }),

  getters: {
    isOpen: (state) => Boolean(state.current),

    /** Sales minus refunds of the shift. */
    netSales(state) {
      if (!state.current) return 0
      const refunds = state.current.refunds
      return state.current.totals.sales - refunds.cash - refunds.card - refunds.transfer
    },
    salesGoal: (state) => state.current?.salesGoal || 0,
    goalProgress() {
      return this.salesGoal ? Math.min(100, (this.netSales / this.salesGoal) * 100) : 0
    },
    tickets: (state) => state.current?.totals.tickets || 0,
    averageTicket() {
      return this.tickets ? this.netSales / this.tickets : 0
    },
    cardTotal: (state) => (state.current ? state.current.totals.card - state.current.refunds.card : 0),
    transferTotal: (state) =>
      state.current ? state.current.totals.transfer - state.current.refunds.transfer : 0,
  },

  actions: {
    async load() {
      const status = await getRegisterStatus()
      this.current = status.shift
      this.lastClosing = status.lastClosing
      this.nextShiftId = status.nextShiftId
      this.suggestedOpeningFloat = status.suggestedOpeningFloat
      this.loaded = true
    },

    async loadOptions() {
      if (!this.registers.length || !this.denominations.length) {
        const [registers, denominations] = await Promise.all([listRegisters(), listDenominations()])
        this.registers = registers
        this.denominations = denominations
      }
    },

    async open({ registerId, openingFloat, openingNote }) {
      await openShift({ registerId, openingFloat, openingNote })
      this.audit = null
      await this.load()
    },

    async close({ quantityByDenomination, coinsCounted, nextFloat }) {
      this.audit = await closeShift({ quantityByDenomination, coinsCounted, nextFloat })
      await this.load()
      return this.audit
    },

    clearAudit() {
      this.audit = null
    },
  },
})
