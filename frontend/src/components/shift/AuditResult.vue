<template>
  <div class="space-y-5">
    <div class="anim-fade bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-xl overflow-hidden">
      <div class="px-4 h-11 flex items-center justify-between border-b border-zinc-200 dark:border-zinc-800">
        <h3 class="text-sm font-semibold">Resultado de auditoría</h3>
        <Badge :tone="status.tone" size="md">{{ status.label }}</Badge>
      </div>
      <div class="p-4 grid grid-cols-3 gap-3">
        <div>
          <div :class="label">Efectivo esperado</div>
          <div class="num text-xl font-semibold mt-1">{{ money(audit.cashExpected) }}</div>
        </div>
        <div>
          <div :class="label">Efectivo contado</div>
          <div class="num text-xl font-semibold mt-1">{{ money(audit.cashCounted) }}</div>
        </div>
        <div>
          <div :class="label">Diferencia</div>
          <div :class="['num text-xl font-semibold mt-1', status.text]">{{ money(audit.cashDifference) }}</div>
        </div>
      </div>
      <details class="border-t border-zinc-200 dark:border-zinc-800 px-4 py-3 text-sm">
        <summary class="cursor-pointer text-zinc-500">Cómo se calculó el esperado</summary>
        <div class="mt-3 space-y-1 text-zinc-600 dark:text-zinc-400 max-w-sm">
          <div v-for="row in breakdown" :key="row.label" class="flex justify-between">
            <span>{{ row.label }}</span>
            <span class="num">{{ row.value }}</span>
          </div>
        </div>
      </details>
    </div>

    <div class="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-xl p-4 space-y-2 text-sm">
      <div class="flex justify-between">
        <span class="text-zinc-500">Vouchers datáfono</span>
        <span class="num">{{ money(audit.cardTotal) }}</span>
      </div>
      <div class="flex justify-between">
        <span class="text-zinc-500">Transferencias</span>
        <span class="num">{{ money(audit.transferTotal) }}</span>
      </div>
      <div class="flex justify-between border-t border-zinc-200 dark:border-zinc-800 pt-2">
        <span class="text-zinc-500">Base para el próximo turno</span>
        <span class="num">{{ money(audit.nextFloat) }}</span>
      </div>
      <div class="flex justify-between">
        <span class="font-medium">Efectivo a entregar</span>
        <span class="num font-semibold">{{ money(audit.cashToDeliver) }}</span>
      </div>
    </div>
  </div>
</template>

<script>
import { formatMoney } from '../../utils/money'
import { LABEL } from '../../utils/styles'
import Badge from '../base/Badge.vue'

/** Esperado vs. contado tras el cierre, con el desglose del cálculo. */
export default {
  name: 'AuditResult',
  components: { Badge },
  props: {
    audit: { type: Object, required: true },
  },
  data() {
    return { label: LABEL }
  },
  computed: {
    status() {
      const difference = this.audit.cashDifference
      if (difference === 0) return { label: 'Cuadre exacto', tone: 'emerald', text: 'text-emerald-600 dark:text-emerald-400' }
      if (difference < 0) return { label: 'Faltante', tone: 'rose', text: 'text-rose-600 dark:text-rose-400' }
      return { label: 'Sobrante', tone: 'amber', text: 'text-amber-600 dark:text-amber-400' }
    },
    breakdown() {
      const audit = this.audit
      return [
        { label: 'Base inicial', value: formatMoney(audit.openingFloat) },
        { label: 'Ventas en efectivo', value: '+' + formatMoney(audit.cashSales) },
        { label: 'Ingresos de caja', value: '+' + formatMoney(audit.cashIn) },
        { label: 'Egresos de caja', value: '-' + formatMoney(audit.cashOut) },
        { label: 'Devoluciones en efectivo', value: '-' + formatMoney(audit.cashRefunds) },
      ]
    },
  },
  methods: {
    money: formatMoney,
  },
}
</script>
