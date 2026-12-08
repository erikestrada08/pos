<template>
  <div class="h-full flex flex-col">
    <AppHeader />
    <GoalBar />
    <main class="flex-1 min-h-0">
      <router-view />
    </main>
  </div>

  <PaymentModal v-if="modal === 'payment'" />
  <OpenShiftForm v-if="drawer === 'openShift'" />
  <CloseShiftForm v-if="drawer === 'closeShift' && isOpen" />
  <BaseDrawer v-if="drawer === 'audit' && audit" title="Caja cerrada" :subtitle="auditSubtitle" @close="finishAudit">
    <AuditResult :audit="audit" />
    <template #footer>
      <BaseButton variant="primary" size="lg" block @click="finishAudit">Entendido</BaseButton>
    </template>
  </BaseDrawer>

  <Teleport to="body">
    <div class="fixed bottom-5 left-1/2 -translate-x-1/2 z-50" aria-live="polite">
      <div
        v-if="toast"
        :key="toast.id"
        class="anim-fade flex items-center gap-2 h-10 px-4 rounded-full bg-zinc-900 text-white dark:bg-white dark:text-zinc-900 text-sm shadow-lg whitespace-nowrap"
      >
        <AppIcon
          :name="toast.tone === 'error' ? 'alert' : 'check'"
          :size="toast.tone === 'error' ? 'w-4 h-4 text-rose-400 dark:text-rose-600' : 'w-4 h-4 text-emerald-400 dark:text-emerald-600'"
        />
        {{ toast.message }}
      </div>
    </div>
  </Teleport>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useUiStore } from '../stores/ui'
import { useShiftStore } from '../stores/shift'
import { useCartStore } from '../stores/cart'
import { useCatalogStore } from '../stores/catalog'
import { useMovementsStore } from '../stores/movements'
import { useSessionStore, LOCK_REASONS } from '../stores/session'
import { registerHotkeys, unregisterHotkeys } from '../utils/hotkeys'
import { startIdleWatch, stopIdleWatch } from '../utils/idle'
import { formatShiftNumber, formatTime } from '../utils/format'
import AppIcon from '../components/base/AppIcon.vue'
import BaseButton from '../components/base/BaseButton.vue'
import BaseDrawer from '../components/base/BaseDrawer.vue'
import AppHeader from '../components/header/AppHeader.vue'
import GoalBar from '../components/header/GoalBar.vue'
import PaymentModal from '../components/payment/PaymentModal.vue'
import OpenShiftForm from '../components/shift/OpenShiftForm.vue'
import CloseShiftForm from '../components/shift/CloseShiftForm.vue'
import AuditResult from '../components/shift/AuditResult.vue'

/**
 * Envuelve toda la app: encabezado, barra de meta, la vista actual y lo que
 * flota encima (cobro, panel de caja, avisos). Registra los atajos globales
 * y vigila la inactividad mientras hay sesión. Nunca se desmonta al bloquear.
 */
export default {
  name: 'AppLayout',
  components: {
    AppIcon,
    BaseButton,
    BaseDrawer,
    AppHeader,
    GoalBar,
    PaymentModal,
    OpenShiftForm,
    CloseShiftForm,
    AuditResult,
  },
  computed: {
    ...mapState(useUiStore, ['modal', 'drawer', 'toast', 'hasOverlay']),
    ...mapState(useShiftStore, ['isOpen', 'audit']),
    ...mapState(useCartStore, ['isEmpty']),
    ...mapState(useCatalogStore, ['query']),
    ...mapState(useSessionStore, ['isAuthenticated', 'idleTimeoutMinutes', 'lockOnSuspend']),
    auditSubtitle() {
      const audit = this.audit
      return `Turno ${formatShiftNumber(audit.shiftId)} · ${audit.registerName} · ${formatTime(audit.closedAt)}`
    },
  },
  watch: {
    async isAuthenticated(isNowAuthenticated) {
      this.stopWatchingIdle()
      if (!isNowAuthenticated) return
      this.startWatchingIdle()
      try {
        await this.loadShift()
      } catch (error) {
        this.showError(error)
      }
    },
  },
  async mounted() {
    this.hotkeys = registerHotkeys({
      F2: this.onSearchKey,
      F9: this.onPayKey,
      Escape: this.onEscapeKey,
    })
    try {
      await Promise.all([this.loadShift(), this.loadCatalog(), this.loadInvoiceNumber(), this.loadMovements()])
    } catch (error) {
      this.showError(error)
    }
  },
  beforeUnmount() {
    unregisterHotkeys(this.hotkeys)
    this.stopWatchingIdle()
  },
  methods: {
    ...mapActions(useUiStore, [
      'openModal',
      'closeOverlay',
      'closeDrawer',
      'requestSearchFocus',
      'requestModalSubmit',
      'showError',
    ]),
    ...mapActions(useShiftStore, { loadShift: 'load', clearAudit: 'clearAudit' }),
    ...mapActions(useCartStore, ['loadInvoiceNumber']),
    ...mapActions(useCatalogStore, { loadCatalog: 'load', setQuery: 'setQuery' }),
    ...mapActions(useMovementsStore, { loadMovements: 'load' }),
    ...mapActions(useSessionStore, { lockSession: 'lock', touchSession: 'touch' }),

    startWatchingIdle() {
      this.idleWatch = startIdleWatch({
        idleTimeoutMinutes: this.idleTimeoutMinutes,
        lockOnSuspend: this.lockOnSuspend,
        onIdle: () => this.lockSession(LOCK_REASONS.idle),
        onSuspend: () => this.lockSession(LOCK_REASONS.suspend),
        onActivity: () => this.touchSession(),
      })
    },

    stopWatchingIdle() {
      stopIdleWatch(this.idleWatch)
      this.idleWatch = null
    },

    finishAudit() {
      this.closeDrawer()
      this.clearAudit()
    },

    /** F2: ir a la venta y enfocar la búsqueda. */
    async onSearchKey(event) {
      if (!this.isAuthenticated) return
      event.preventDefault()
      if (this.hasOverlay) return
      if (this.$route.path !== '/') await this.$router.push('/')
      this.requestSearchFocus()
    },

    /** F9: abrir el cobro, o confirmarlo si ya está abierto. */
    onPayKey(event) {
      if (!this.isAuthenticated) return
      event.preventDefault()
      if (this.modal === 'payment') return this.requestModalSubmit()
      if (this.hasOverlay) return
      if (this.$route.path === '/' && this.isOpen && !this.isEmpty) this.openModal('payment')
    },

    /** Esc: cerrar modal/panel; si no hay, volver a la venta; en la venta, limpiar la búsqueda. */
    onEscapeKey() {
      if (!this.isAuthenticated) return
      if (this.closeOverlay()) return
      if (this.$route.path !== '/') this.$router.push('/')
      else if (this.query) this.setQuery('')
    },
  },
}
</script>
