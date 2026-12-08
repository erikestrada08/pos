<template>
  <form class="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-xl p-4" @submit.prevent="search(searchText)">
    <div class="flex gap-2">
      <BaseInput
        ref="input"
        v-model="searchText"
        icon="search"
        size="lg"
        uppercase
        placeholder="Número de factura, ej: FAC-00984"
        class="flex-1"
      />
      <BaseButton type="submit" variant="primary" size="lg">Buscar</BaseButton>
    </div>
    <div class="mt-3 flex flex-wrap items-center gap-2 text-xs text-zinc-500">
      Recientes:
      <Pill
        v-for="recentInvoice in recentInvoices"
        :key="recentInvoice.invoiceNumber"
        size="xs"
        class="num"
        @click="pick(recentInvoice.invoiceNumber)"
      >
        {{ recentInvoice.invoiceNumber }} · {{ time(recentInvoice.createdAt) }}
      </Pill>
    </div>
  </form>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useReturnsStore } from '../../stores/returns'
import { formatTime } from '../../utils/format'
import BaseButton from '../base/BaseButton.vue'
import BaseInput from '../base/BaseInput.vue'
import Pill from '../base/Pill.vue'

export default {
  name: 'InvoiceSearch',
  components: { BaseButton, BaseInput, Pill },
  data() {
    return { searchText: '' }
  },
  computed: {
    ...mapState(useReturnsStore, ['recentInvoices', 'query']),
  },
  watch: {
    query: {
      immediate: true,
      handler(lastSearchedText) {
        this.searchText = lastSearchedText
      },
    },
  },
  mounted() {
    this.$refs.input.focus()
  },
  methods: {
    ...mapActions(useReturnsStore, ['search']),
    time: formatTime,
    pick(invoiceNumber) {
      this.searchText = invoiceNumber
      this.search(invoiceNumber)
    },
  },
}
</script>
