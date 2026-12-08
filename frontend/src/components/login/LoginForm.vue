<template>
  <form class="space-y-4" novalidate @submit.prevent="submit">
    <label class="block">
      <span :class="label">Cédula</span>
      <MaskedInput
        ref="documentNumber"
        v-model="documentNumber"
        icon="idCard"
        size="lg"
        inputmode="numeric"
        placeholder="Número de cédula"
        :visible-tail-length="4"
        :allowed-character="digitPattern"
        reveal-label="Mantén presionado para ver la cédula"
        :disabled="submitting"
        class="mt-1"
      />
    </label>
    <div>
      <span :class="label">PIN</span>
      <div class="mt-1">
        <PinInput ref="pin" v-model="pin" :disabled="submitting" @complete="submit" />
      </div>
    </div>
    <BaseButton type="submit" variant="primary" size="lg" block :disabled="submitting">
      {{ submitting ? 'Ingresando…' : 'Ingresar' }}
    </BaseButton>
    <p v-if="errorMessage" class="flex items-center gap-2 text-sm text-rose-600 dark:text-rose-400" role="alert">
      <AppIcon name="alert" size="w-4 h-4 shrink-0" />
      {{ errorMessage }}
    </p>
  </form>
</template>

<script>
import { mapActions, mapState } from 'pinia'
import { useSessionStore } from '../../stores/session'
import { LABEL } from '../../utils/styles'
import AppIcon from '../base/AppIcon.vue'
import BaseButton from '../base/BaseButton.vue'
import MaskedInput from '../base/MaskedInput.vue'
import PinInput from '../base/PinInput.vue'

/**
 * Cédula + PIN. Enter (o completar el PIN) envía; un fallo muestra el error en línea y limpia el PIN.
 * La última cédula que entró se precarga como sugerencia y el foco va directo al PIN.
 * La cédula se ve enmascarada salvo los últimos 4 dígitos; el ojo la muestra mientras se presiona.
 */
export default {
  name: 'LoginForm',
  components: { AppIcon, BaseButton, MaskedInput, PinInput },
  emits: [],
  data() {
    return {
      documentNumber: '',
      pin: '',
      errorMessage: '',
      submitting: false,
      label: LABEL,
      digitPattern: /[0-9]/,
    }
  },
  computed: {
    ...mapState(useSessionStore, ['lastDocumentNumber']),
  },
  mounted() {
    // data() corre antes que los computed: la sugerencia se copia aquí.
    this.documentNumber = this.lastDocumentNumber || ''
    if (this.documentNumber) this.$refs.pin.focus()
    else this.$refs.documentNumber.focus()
  },
  methods: {
    ...mapActions(useSessionStore, ['login']),

    async submit() {
      if (this.submitting) return
      this.submitting = true
      this.errorMessage = ''
      try {
        await this.login({ documentNumber: this.documentNumber.trim(), pin: this.pin })
      } catch (error) {
        this.errorMessage = error?.message || String(error)
        this.pin = ''
      } finally {
        this.submitting = false
      }
      if (this.errorMessage) this.$nextTick(() => this.focusAfterFailure())
    },

    focusAfterFailure() {
      if (this.documentNumber.trim()) this.$refs.pin.focus()
      else this.$refs.documentNumber.focus()
    },
  },
}
</script>
