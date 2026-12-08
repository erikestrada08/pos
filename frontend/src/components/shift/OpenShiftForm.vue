<template>
  <BaseDrawer title="Abrir caja" :subtitle="subtitle" @close="closeDrawer">
    <label class="block">
      <span :class="label">Caja</span>
      <BaseSelect v-model="registerId" :options="registerOptions" class="mt-1" />
    </label>
    <div class="flex justify-between text-sm h-10 items-center px-3 rounded-lg bg-zinc-50 dark:bg-zinc-800/50">
      <span class="text-zinc-500">Base sugerida</span>
      <span class="num font-medium">{{ money(suggestedOpeningFloat) }}</span>
    </div>
    <label class="block">
      <span :class="label">Base real contada</span>
      <MoneyInput ref="openingFloat" v-model="openingFloat" size="lgx" class="mt-1" />
    </label>
    <label class="block">
      <span :class="label">Nota</span>
      <textarea
        v-model="openingNote"
        rows="3"
        :class="['w-full py-2 mt-1 resize-none text-sm', inputClass]"
        placeholder="Opcional"
      ></textarea>
    </label>
    <div v-if="lastClosing" class="p-3 rounded-lg border border-zinc-200 dark:border-zinc-800 text-xs text-zinc-500 space-y-1">
      <div class="font-medium text-zinc-700 dark:text-zinc-300">
        Último cierre · Turno {{ shiftNumber(lastClosing.shiftId) }} · {{ time(lastClosing.closedAt) }}
      </div>
      <div class="flex justify-between">
        <span>Diferencia en efectivo</span>
        <span :class="['num font-medium', differenceClass]">{{ money(lastClosing.cashDifference) }}</span>
      </div>
    </div>

    <template #footer>
      <div class="flex gap-2">
        <BaseButton size="lg" class="flex-1" @click="closeDrawer">Cancelar</BaseButton>
        <BaseButton
          variant="primary"
          size="lg"
          icon="unlock"
          class="flex-[2]"
          :disabled="!registerId || submitting"
          @click="submit"
        >
          Abrir caja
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
import { useMovementsStore } from '../../stores/movements'
import { useReturnsStore } from '../../stores/returns'
import { formatMoney } from '../../utils/money'
import { formatShiftNumber, formatTime } from '../../utils/format'
import { INPUT, LABEL } from '../../utils/styles'
import BaseButton from '../base/BaseButton.vue'
import BaseDrawer from '../base/BaseDrawer.vue'
import BaseSelect from '../base/BaseSelect.vue'
import MoneyInput from '../base/MoneyInput.vue'

export default {
  name: 'OpenShiftForm',
  components: { BaseButton, BaseDrawer, BaseSelect, MoneyInput },
  data() {
    return {
      registerId: null,
      openingFloat: 0,
      openingNote: '',
      submitting: false,
      inputClass: INPUT,
      label: LABEL,
    }
  },
  computed: {
    ...mapState(useShiftStore, ['registers', 'suggestedOpeningFloat', 'lastClosing', 'nextShiftId', 'current']),
    ...mapState(useSessionStore, ['user']),
    registerOptions() {
      return this.registers.map((register) => ({ value: register.id, label: register.name }))
    },
    subtitle() {
      return `Turno ${formatShiftNumber(this.nextShiftId)} · ${this.user?.fullName || ''}`
    },
    differenceClass() {
      const difference = this.lastClosing.cashDifference
      return difference === 0 ? 'text-emerald-600' : difference < 0 ? 'text-rose-600' : 'text-amber-600'
    },
  },
  async created() {
    this.openingFloat = this.suggestedOpeningFloat
    await this.loadOptions()
    this.registerId = this.registers[0]?.id ?? null
  },
  mounted() {
    setTimeout(() => this.$refs.openingFloat?.select(), 50)
  },
  methods: {
    ...mapActions(useShiftStore, ['open', 'loadOptions']),
    ...mapActions(useUiStore, ['closeDrawer', 'showToast', 'showError', 'requestSearchFocus']),
    ...mapActions(useCartStore, { clearCart: 'clear', loadInvoiceNumber: 'loadInvoiceNumber' }),
    ...mapActions(useMovementsStore, { loadMovements: 'load' }),
    ...mapActions(useReturnsStore, { resetReturns: 'reset', loadReturns: 'load' }),
    money: formatMoney,
    shiftNumber: formatShiftNumber,
    time: formatTime,

    async submit() {
      this.submitting = true
      try {
        await this.open({
          registerId: Number(this.registerId),
          openingFloat: this.openingFloat,
          openingNote: this.openingNote.trim(),
        })
        this.clearCart()
        this.resetReturns()
        await Promise.all([this.loadInvoiceNumber(), this.loadMovements(), this.loadReturns()])
        this.closeDrawer()
        if (this.$route.path !== '/') await this.$router.push('/')
        this.showToast(`Turno ${formatShiftNumber(this.current.id)} abierto con base ${formatMoney(this.openingFloat)}`)
        this.requestSearchFocus()
      } catch (error) {
        this.showError(error)
      } finally {
        this.submitting = false
      }
    },
  },
}
</script>
