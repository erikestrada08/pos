<template>
  <div class="h-full grid place-items-center p-8 text-center">
    <div>
      <div class="mx-auto w-12 h-12 rounded-full bg-zinc-100 dark:bg-zinc-800 grid place-items-center text-zinc-400">
        <AppIcon name="lock" size="w-5 h-5" />
      </div>
      <p class="mt-3 font-medium">Caja cerrada</p>
      <p class="text-sm text-zinc-500 mt-1">Abre la caja para empezar a vender</p>
      <BaseButton variant="primary" size="lg" icon="unlock" class="mt-5"@click="openDrawer('openShift')">
        Abrir caja
      </BaseButton>
      <p v-if="lastClosing" class="mt-6 text-xs text-zinc-500">
        Último cierre: turno {{ shiftNumber }} a las {{ closedAt }} · diferencia
        <span :class="['num font-medium', diffClass]">{{ diffText }}</span>
      </p>
    </div>
  </div>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useShiftStore } from '../../stores/shift'
import { useUiStore } from '../../stores/ui'
import { formatMoney } from '../../utils/money'
import { formatShiftNumber, formatTime } from '../../utils/format'
import AppIcon from '../base/AppIcon.vue'
import BaseButton from '../base/BaseButton.vue'

/** Reemplaza al carrito cuando la caja está cerrada. */
export default {
  name: 'ClosedRegisterPanel',
  components: { AppIcon, BaseButton },
  computed: {
    ...mapState(useShiftStore, ['lastClosing']),
    shiftNumber() {
      return formatShiftNumber(this.lastClosing.shiftId)
    },
    closedAt() {
      return formatTime(this.lastClosing.closedAt)
    },
    diffText() {
      return formatMoney(this.lastClosing.cashDifference)
    },
    diffClass() {
      const difference = this.lastClosing.cashDifference
      return difference === 0 ? 'text-emerald-600' : difference < 0 ? 'text-rose-600' : 'text-amber-600'
    },
  },
  methods: {
    ...mapActions(useUiStore, ['openDrawer']),
  },
}
</script>
