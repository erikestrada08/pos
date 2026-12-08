<template>
  <PageLayout title="Devoluciones">
    <div class="max-w-5xl mx-auto p-4 space-y-4">
      <p v-if="returnWindowDays" class="flex items-center gap-2 text-sm text-zinc-500">
        <AppIcon name="alert" size="w-4 h-4 text-zinc-400" />
        Se aceptan devoluciones hasta {{ returnWindowDays }} días después de la venta
      </p>
      <InvoiceSearch />

      <template v-if="invoice">
        <div :class="card">
          <div class="px-5 py-3.5 flex flex-wrap items-center gap-x-4 gap-y-1 border-b border-zinc-200 dark:border-zinc-800">
            <span class="font-semibold num">{{ invoice.invoiceNumber }}</span>
            <span class="text-sm text-zinc-500 num">{{ date(invoice.createdAt) }} {{ time(invoice.createdAt) }}</span>
            <span class="text-sm text-zinc-500">{{ invoice.customerName }}</span>
            <span class="text-sm text-zinc-500">{{ methodLabel(invoice.paymentMethod) }}</span>
            <div class="flex-1"></div>
            <span class="text-sm num font-medium">{{ money(invoice.total) }}</span>
          </div>
          <div
            v-if="isInvoiceReturnable"
            class="px-5 py-2 text-xs text-zinc-500 border-b border-zinc-100 dark:border-zinc-800"
          >
            Se puede devolver hasta el <span class="num">{{ date(invoice.returnDeadline) }} {{ time(invoice.returnDeadline) }}</span>
          </div>
          <div
            v-else
            class="px-5 py-2 flex items-center gap-2 text-sm text-rose-700 bg-rose-50 border-b border-rose-100 dark:text-rose-300 dark:bg-rose-500/10 dark:border-rose-500/20"
          >
            <AppIcon name="alert" size="w-4 h-4" />
            Esta factura superó el plazo de devolución
          </div>
          <div class="divide-y divide-zinc-100 dark:divide-zinc-800">
            <ReturnItemRow
              v-for="saleItem in invoice.items"
              :key="saleItem.id"
              :item="saleItem"
              :quantity="quantityBySaleItemId[saleItem.id] || 0"
              @toggle="toggleItem(saleItem)"
              @update:quantity="setQuantity(saleItem, $event)"
            />
          </div>
        </div>
        <div class="grid md:grid-cols-2 gap-4">
          <ReturnDetailsForm />
          <ReturnSummary />
        </div>
      </template>
      <div v-else-if="notFound" :class="[card, 'p-10 text-center text-sm text-zinc-500']">
        No se encontró la factura <b class="num text-zinc-800 dark:text-zinc-200">{{ query }}</b>
      </div>
      <div
        v-else
        class="rounded-xl border border-dashed border-zinc-200 dark:border-zinc-800 p-10 text-center text-sm text-zinc-500"
      >
        Busca una factura para ver sus productos
      </div>

      <div v-if="list.length" :class="card">
        <div class="px-5 h-12 flex items-center border-b border-zinc-200 dark:border-zinc-800 text-sm font-semibold">
          Devoluciones del turno
        </div>
        <div
          v-for="saleReturn in newestReturns"
          :key="saleReturn.id"
          class="px-5 py-3 flex items-center gap-4 text-sm border-b last:border-0 border-zinc-100 dark:border-zinc-800"
        >
          <span class="num text-zinc-500 w-11">{{ time(saleReturn.createdAt) }}</span>
          <span class="num">{{ saleReturn.invoiceNumber }}</span>
          <span class="flex-1 truncate text-zinc-500">
            {{ saleReturn.reason }} · {{ saleReturn.itemCondition === 'waste' ? 'Merma' : 'Stock bueno' }} · {{ methodLabel(saleReturn.refundMethod) }}
          </span>
          <span class="num font-medium text-rose-600 dark:text-rose-400">-{{ money(saleReturn.total) }}</span>
        </div>
      </div>
    </div>
  </PageLayout>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useReturnsStore } from '../stores/returns'
import { useUiStore } from '../stores/ui'
import { formatMoney } from '../utils/money'
import { paymentMethodLabel, formatTime, formatDate } from '../utils/format'
import { CARD } from '../utils/styles'
import PageLayout from '../layouts/PageLayout.vue'
import AppIcon from '../components/base/AppIcon.vue'
import InvoiceSearch from '../components/returns/InvoiceSearch.vue'
import ReturnItemRow from '../components/returns/ReturnItemRow.vue'
import ReturnDetailsForm from '../components/returns/ReturnDetailsForm.vue'
import ReturnSummary from '../components/returns/ReturnSummary.vue'

export default {
  name: 'ReturnsView',
  components: { PageLayout, AppIcon, InvoiceSearch, ReturnItemRow, ReturnDetailsForm, ReturnSummary },
  data() {
    return { card: CARD }
  },
  computed: {
    ...mapState(useReturnsStore, [
      'invoice',
      'quantityBySaleItemId',
      'query',
      'notFound',
      'list',
      'returnWindowDays',
      'isInvoiceReturnable',
    ]),
    newestReturns() {
      return [...this.list].reverse()
    },
  },
  async mounted() {
    try {
      await this.load()
    } catch (error) {
      this.showError(error)
    }
  },
  methods: {
    ...mapActions(useReturnsStore, ['load', 'toggleItem', 'setQuantity']),
    ...mapActions(useUiStore, ['showError']),
    money: formatMoney,
    methodLabel: paymentMethodLabel,
    time: formatTime,
    date: formatDate,
  },
}
</script>
