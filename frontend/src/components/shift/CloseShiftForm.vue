<template>
  <BaseDrawer title="Cerrar caja" @close="closeDrawer">
    <template #subtitle>
      Turno {{ shiftNumber }} · {{ current.registerName }} ·
      <span class="text-amber-600 dark:text-amber-400">Arqueo ciego</span>
    </template>

    <div class="grid grid-cols-3 gap-3">
      <div v-for="info in infos" :key="info.label">
        <div :class="label">{{ info.label }}</div>
        <div class="text-sm font-medium mt-0.5 num">{{ info.value }}</div>
      </div>
    </div>

    <CashCountTable
      v-model:counts="quantityByDenomination"
      v-model:coins="coinsCounted"
      :denominations="denominations"
    />

    <div :class="[card, 'p-4 space-y-3']">
      <h3 class="text-sm font-semibold">Otros medios y resumen</h3>
      <div class="flex justify-between text-sm">
        <span class="text-zinc-500">Vouchers datáfono</span>
        <span class="num">{{ money(cardTotal) }}</span>
      </div>
      <div class="flex justify-between text-sm">
        <span class="text-zinc-500">Transferencias</span>
        <span class="num">{{ money(transferTotal) }}</span>
      </div>
      <label class="flex items-center justify-between gap-3 border-t border-zinc-200 dark:border-zinc-800 pt-3">
        <span class="text-sm text-zinc-500">Base para el próximo turno</span>
        <MoneyInput v-model="nextFloat" size="sm" width="w-36" align="right" />
      </label>
      <div class="flex justify-between items-baseline">
        <span class="text-sm font-medium">Efectivo a entregar</span>
        <span class="num text-xl font-semibold">{{ money(cashToDeliver) }}</span>
      </div>
    </div>

    <p class="flex items-center gap-2 text-xs text-zinc-500">
      <AppIcon name="lock" size="w-3.5 h-3.5" />
      El resultado de la auditoría se muestra al confirmar el cierre.
    </p>

    <template #footer>
      <template v-if="confirming">
        <p class="text-sm mb-3">
          ¿Cerrar el turno {{ shiftNumber }} con <b class="num">{{ money(cashCounted) }}</b> contados en efectivo?
          <span class="text-zinc-500">Después no podrás modificar el conteo.</span>
        </p>
        <div class="flex gap-2">
          <BaseButton size="lg" class="flex-1" @click="confirming = false">Revisar conteo</BaseButton>
          <BaseButton variant="dark" size="lg" class="flex-1" :disabled="submitting" @click="submit">
            Confirmar cierre
          </BaseButton>
        </div>
      </template>
      <div v-else class="flex gap-2">
        <BaseButton size="lg" class="flex-1" @click="closeDrawer">Cancelar</BaseButton>
        <BaseButton variant="dark" size="lg" icon="lock" class="flex-[2]" @click="confirming = true">
          Cerrar caja
        </BaseButton>
      </div>
    </template>
  </BaseDrawer>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useShiftStore } from '../../stores/shift'
import { useSessionStore } from '../../stores/session'
import { useUiStore } from '../../stores/ui'
import { useCartStore } from '../../stores/cart'
import { formatMoney } from '../../utils/money'
import { formatShiftNumber, formatTime } from '../../utils/format'
import { CARD, LABEL } from '../../utils/styles'
import AppIcon from '../base/AppIcon.vue'
import BaseButton from '../base/BaseButton.vue'
import BaseDrawer from '../base/BaseDrawer.vue'
import MoneyInput from '../base/MoneyInput.vue'
import CashCountTable from './CashCountTable.vue'

const CLOCK_REFRESH_MS = 15000
const currentTime = () => formatTime(new Date().toISOString())

/** Cierre con arqueo ciego: el cajero cuenta sin ver el efectivo esperado. */
export default {
  name: 'CloseShiftForm',
  components: { AppIcon, BaseButton, BaseDrawer, MoneyInput, CashCountTable },
  data() {
    return {
      quantityByDenomination: {},
      coinsCounted: 0,
      nextFloat: 0,
      confirming: false,
      submitting: false,
      currentTime: currentTime(),
      card: CARD,
      label: LABEL,
    }
  },
  computed: {
    ...mapState(useShiftStore, ['current', 'denominations', 'suggestedOpeningFloat', 'cardTotal', 'transferTotal']),
    ...mapState(useSessionStore, ['user']),
    shiftNumber() {
      return formatShiftNumber(this.current.id)
    },
    infos() {
      return [
        { label: 'Cajero', value: this.user?.fullName },
        { label: 'Apertura', value: formatTime(this.current.openedAt) },
        { label: 'Hora actual', value: this.currentTime },
      ]
    },
    cashCounted() {
      const billsCounted = this.denominations.reduce(
        (sum, denomination) => sum + denomination * (this.quantityByDenomination[denomination] || 0),
        0,
      )
      return billsCounted + this.coinsCounted
    },
    cashToDeliver() {
      return Math.max(0, this.cashCounted - this.nextFloat)
    },
  },
  watch: {
    // Si el cajero cambia el conteo después de pedir confirmación, vuelve a revisar.
    quantityByDenomination: {
      deep: true,
      handler() {
        this.confirming = false
      },
    },
    coinsCounted() {
      this.confirming = false
    },
  },
  created() {
    this.nextFloat = this.suggestedOpeningFloat
    this.loadOptions()
    this.clockTimer = setInterval(() => (this.currentTime = currentTime()), CLOCK_REFRESH_MS)
  },
  beforeUnmount() {
    clearInterval(this.clockTimer)
  },
  methods: {
    ...mapActions(useShiftStore, ['close', 'loadOptions']),
    ...mapActions(useUiStore, ['closeDrawer', 'openDrawer', 'showToast', 'showError']),
    ...mapActions(useCartStore, { clearCart: 'clear' }),
    money: formatMoney,

    async submit() {
      this.submitting = true
      try {
        await this.close({
          quantityByDenomination: this.quantityByDenomination,
          coinsCounted: this.coinsCounted,
          nextFloat: this.nextFloat,
        })
        this.clearCart()
        if (this.$route.path !== '/') await this.$router.push('/')
        this.openDrawer('audit')
        this.showToast('Turno cerrado')
      } catch (error) {
        this.showError(error)
      } finally {
        this.submitting = false
      }
    },
  },
}
</script>
