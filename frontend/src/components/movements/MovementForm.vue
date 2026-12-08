<template>
  <form :class="[card, 'p-5 space-y-4']" @submit.prevent="submit">
    <h3 class="text-sm font-semibold">Registrar movimiento</h3>
    <SegmentedControl v-model="movementType" :options="typeOptions" />
    <label class="block">
      <span :class="label">Categoría</span>
      <BaseSelect v-model="categoryId" :options="categoryOptions" class="mt-1" />
    </label>
    <label class="block">
      <span :class="label">Monto</span>
      <MoneyInput ref="amount" v-model="amount" size="lgx" class="mt-1" />
    </label>
    <label class="block">
      <span :class="label">Referencia / nota</span>
      <BaseInput v-model="note" class="mt-1" placeholder="Ej: Pago hielo y bolsas" />
    </label>
    <BaseButton type="submit" variant="primary" size="lg" block :disabled="submitting">Guardar movimiento</BaseButton>
  </form>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useMovementsStore } from '../../stores/movements'
import { useUiStore } from '../../stores/ui'
import { formatMoney } from '../../utils/money'
import { CARD, LABEL } from '../../utils/styles'
import BaseButton from '../base/BaseButton.vue'
import BaseInput from '../base/BaseInput.vue'
import BaseSelect from '../base/BaseSelect.vue'
import MoneyInput from '../base/MoneyInput.vue'
import SegmentedControl from '../base/SegmentedControl.vue'

export default {
  name: 'MovementForm',
  components: { BaseButton, BaseInput, BaseSelect, MoneyInput, SegmentedControl },
  data() {
    return {
      movementType: 'out',
      categoryId: null,
      amount: 0,
      note: '',
      submitting: false,
      typeOptions: [
        { value: 'in', label: 'Ingreso' },
        { value: 'out', label: 'Egreso' },
      ],
      card: CARD,
      label: LABEL,
    }
  },
  computed: {
    ...mapState(useMovementsStore, ['categoriesOfType']),
    categoryOptions() {
      return this.categoriesOfType(this.movementType).map((category) => ({ value: category.id, label: category.name }))
    },
  },
  watch: {
    categoryOptions: { handler: 'selectFirstCategory', immediate: true },
  },
  methods: {
    ...mapActions(useMovementsStore, ['register']),
    ...mapActions(useUiStore, ['showToast', 'showError']),

    selectFirstCategory() {
      this.categoryId = this.categoryOptions[0]?.value ?? null
    },

    async submit() {
      if (!this.amount) {
        this.$refs.amount.focus()
        return
      }
      this.submitting = true
      try {
        const cashMovement = await this.register({
          categoryId: Number(this.categoryId),
          amount: this.amount,
          note: this.note,
        })
        const typeLabel = cashMovement.type === 'in' ? 'Ingreso' : 'Egreso'
        this.showToast(`${typeLabel} de ${formatMoney(cashMovement.amount)} guardado`)
        this.amount = 0
        this.note = ''
      } catch (error) {
        this.showError(error)
      } finally {
        this.submitting = false
      }
    },
  },
}
</script>
