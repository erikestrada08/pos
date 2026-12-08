<template>
  <div class="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-xl p-5 flex flex-col">
    <h3 class="text-sm font-semibold">Resumen</h3>
    <div class="mt-4 flex justify-between text-sm text-zinc-500">
      <span>Unidades</span>
      <span class="num">{{ selectedUnits }}</span>
    </div>
    <div class="mt-2 flex justify-between items-baseline">
      <span class="text-sm">Total a devolver</span>
      <span class="num text-3xl font-semibold tracking-tight">{{ money(totalToRefund) }}</span>
    </div>
    <p v-if="details.refundMethod === 'cash' && totalToRefund" class="mt-3 text-xs text-zinc-500 flex gap-2">
      <AppIcon name="alert" size="w-4 h-4 text-amber-500" />
      Se descontará del efectivo esperado en el cierre.
    </p>
    <p v-if="details.refundMethod === 'exchange' && totalToRefund" class="mt-3 text-xs text-zinc-500 flex gap-2">
      <AppIcon name="alert" size="w-4 h-4 text-zinc-400" />
      Se entrega otra unidad del mismo producto; no hay devolución de dinero.
    </p>
    <p v-if="!isInvoiceReturnable" class="mt-3 text-xs text-rose-600 dark:text-rose-400 flex gap-2">
      <AppIcon name="alert" size="w-4 h-4" />
      Esta factura superó el plazo de devolución
    </p>
    <div class="flex-1 min-h-4"></div>
    <BaseButton
      variant="primary"
      size="lg"
      block
      class="mt-4"
      :disabled="!isInvoiceReturnable || !totalToRefund || submitting"
      @click="submit"
    >
      Confirmar devolución
    </BaseButton>
  </div>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useReturnsStore } from '../../stores/returns'
import { useShiftStore } from '../../stores/shift'
import { useUiStore } from '../../stores/ui'
import { formatMoney } from '../../utils/money'
import AppIcon from '../base/AppIcon.vue'
import BaseButton from '../base/BaseButton.vue'

export default {
  name: 'ReturnSummary',
  components: { AppIcon, BaseButton },
  data() {
    return { submitting: false }
  },
  computed: {
    ...mapState(useReturnsStore, ['selectedUnits', 'totalToRefund', 'details', 'isInvoiceReturnable']),
  },
  methods: {
    ...mapActions(useReturnsStore, ['confirm']),
    ...mapActions(useShiftStore, { loadShift: 'load' }),
    ...mapActions(useUiStore, ['showToast', 'showError']),
    money: formatMoney,

    async submit() {
      this.submitting = true
      try {
        const saleReturn = await this.confirm()
        await this.loadShift() // la meta y el esperado del cierre cambian
        this.showToast(`Devolución registrada · ${formatMoney(saleReturn.total)}`)
      } catch (error) {
        this.showError(error)
      } finally {
        this.submitting = false
      }
    },
  },
}
</script>
