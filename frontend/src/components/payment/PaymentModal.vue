<template>
  <BaseModal @close="closeModal">
    <div @keydown.enter="onEnter">
      <div class="p-5 flex items-start justify-between">
        <div>
          <div class="text-xs font-medium text-zinc-500 dark:text-zinc-400">Total a cobrar · {{ invoiceNumber }}</div>
          <div class="text-3xl font-semibold tracking-tight num mt-1">{{ money(total) }}</div>
        </div>
        <button
          type="button"
          class="w-8 h-8 grid place-items-center rounded-md text-zinc-400 hover:bg-zinc-100 dark:hover:bg-zinc-800"
          aria-label="Cerrar"
          @click="closeModal"
        >
          <AppIcon name="x" />
        </button>
      </div>

      <div class="px-5">
        <PaymentMethodPicker v-model="paymentMethod" />
      </div>

      <div ref="body" class="p-5 space-y-4">
        <CashPayment
          v-if="paymentMethod === 'cash'"
          v-model="cashReceived"
          :total="total"
          :change="breakdown.changeGiven"
          :missing="missingAmount"
        />
        <CardPayment v-else-if="paymentMethod === 'card'" v-model="paymentReference" :total="total" />
        <TransferPayment
          v-else-if="paymentMethod === 'transfer'"
          v-model:platform="transferPlatform"
          v-model:reference="paymentReference"
          :platforms="transferPlatforms"
        />
        <MixedPayment
          v-else
          v-model="mixedPayments"
          v-model:platform="transferPlatform"
          :platforms="transferPlatforms"
          :change="breakdown.changeGiven"
          :missing="missingAmount"
        />
      </div>

      <div class="px-5 pb-5 flex gap-2">
        <BaseButton size="lg" class="flex-1" @click="closeModal">Cancelar</BaseButton>
        <BaseButton
          variant="primary"
          size="lg"
          icon="check"
          class="flex-[2]"
          :disabled="!breakdown.isComplete || submitting"
          @click="confirm"
        >
          Confirmar pago
          <Kbd inverse>Enter</Kbd>
        </BaseButton>
      </div>
    </div>
  </BaseModal>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useCartStore } from '../../stores/cart'
import { useShiftStore } from '../../stores/shift'
import { useUiStore } from '../../stores/ui'
import { formatMoney } from '../../utils/money'
import AppIcon from '../base/AppIcon.vue'
import BaseButton from '../base/BaseButton.vue'
import BaseModal from '../base/BaseModal.vue'
import Kbd from '../base/Kbd.vue'
import PaymentMethodPicker from './PaymentMethodPicker.vue'
import CashPayment from './CashPayment.vue'
import CardPayment from './CardPayment.vue'
import TransferPayment from './TransferPayment.vue'
import MixedPayment from './MixedPayment.vue'

/** Charges the cart: picks the form for the payment method and checks the payment covers the total. */
export default {
  name: 'PaymentModal',
  components: {
    AppIcon,
    BaseButton,
    BaseModal,
    Kbd,
    PaymentMethodPicker,
    CashPayment,
    CardPayment,
    TransferPayment,
    MixedPayment,
  },
  data() {
    return {
      paymentMethod: 'cash',
      cashReceived: 0,
      paymentReference: '',
      transferPlatform: '',
      mixedPayments: { cash: 0, card: 0, transfer: 0 },
      submitting: false,
    }
  },
  computed: {
    ...mapState(useCartStore, ['total', 'invoiceNumber', 'transferPlatforms']),
    ...mapState(useUiStore, ['modalSubmitRequest']),

    /**
     * How much goes into each method, the cash handed over, the change (shown before confirming; the
     * backend computes the final one from cashReceived), what is still missing and whether it can be confirmed.
     */
    breakdown() {
      const total = this.total
      if (this.paymentMethod === 'cash') {
        return {
          isComplete: this.cashReceived >= total,
          payments: { cash: total, card: 0, transfer: 0 },
          cashReceived: this.cashReceived,
          changeGiven: Math.max(0, this.cashReceived - total),
          remaining: total - this.cashReceived,
        }
      }
      if (this.paymentMethod === 'card') {
        return { isComplete: true, payments: { cash: 0, card: total, transfer: 0 }, cashReceived: 0, changeGiven: 0, remaining: 0 }
      }
      if (this.paymentMethod === 'transfer') {
        return { isComplete: true, payments: { cash: 0, card: 0, transfer: total }, cashReceived: 0, changeGiven: 0, remaining: 0 }
      }
      const { cash, card, transfer } = this.mixedPayments
      const overpaid = cash + card + transfer - total
      return {
        isComplete: overpaid >= 0 && overpaid <= cash && card + transfer <= total,
        payments: { cash: cash - Math.max(0, overpaid), card, transfer },
        cashReceived: cash,
        changeGiven: Math.max(0, overpaid),
        remaining: -overpaid,
      }
    },
    missingAmount() {
      if (this.paymentMethod === 'cash' && !this.cashReceived) return 0
      return Math.max(0, this.breakdown.remaining)
    },
  },
  watch: {
    paymentMethod() {
      this.focusFirstField()
    },
    modalSubmitRequest() {
      this.confirm()
    },
  },
  async created() {
    this.cashReceived = this.total
    await this.loadPaymentOptions()
    if (!this.transferPlatform) this.transferPlatform = this.transferPlatforms[0] || ''
  },
  mounted() {
    this.focusFirstField()
  },
  methods: {
    ...mapActions(useCartStore, ['checkout', 'loadPaymentOptions']),
    ...mapActions(useShiftStore, { loadShift: 'load' }),
    ...mapActions(useUiStore, ['closeModal', 'showToast', 'showError', 'requestSearchFocus']),
    money: formatMoney,

    focusFirstField() {
      this.$nextTick(() => {
        const firstInput = this.$refs.body?.querySelector('input')
        if (firstInput) {
          firstInput.focus()
          firstInput.select()
        }
      })
    },

    onEnter(event) {
      if (event.target.tagName === 'BUTTON') return
      event.preventDefault()
      this.confirm()
    },

    async confirm() {
      const breakdown = this.breakdown
      if (!breakdown.isComplete || this.submitting) return
      this.submitting = true
      try {
        const createdSale = await this.checkout({
          paymentMethod: this.paymentMethod,
          payments: breakdown.payments,
          cashReceived: breakdown.cashReceived,
          paymentReference: this.paymentReference.trim(),
          transferPlatform: breakdown.payments.transfer > 0 ? this.transferPlatform : '',
        })
        this.closeModal()
        await this.loadShift()
        const changeText = createdSale.changeGiven ? ` · Cambio ${formatMoney(createdSale.changeGiven)}` : ''
        this.showToast(`${createdSale.invoiceNumber} registrada${changeText}`)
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
