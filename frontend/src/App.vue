<template>
  <AppLayout />
  <LoginLayout v-if="!isAuthenticated" />
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useSessionStore } from './stores/session'
import { useUiStore } from './stores/ui'
import AppLayout from './layouts/AppLayout.vue'
import LoginLayout from './layouts/LoginLayout.vue'

/**
 * AppLayout queda siempre montado; el login es una capa encima. Bloquear no
 * desmonta nada, así que el carrito, la vista y el turno se conservan.
 */
export default {
  name: 'App',
  components: { AppLayout, LoginLayout },
  emits: [],
  computed: {
    ...mapState(useSessionStore, ['isAuthenticated']),
  },
  async mounted() {
    this.stopWatchingBackendLocks = this.watchBackendLocks()
    try {
      await this.restore()
    } catch (error) {
      this.showError(error)
    }
  },
  beforeUnmount() {
    if (this.stopWatchingBackendLocks) this.stopWatchingBackendLocks()
  },
  methods: {
    ...mapActions(useSessionStore, ['restore', 'watchBackendLocks']),
    ...mapActions(useUiStore, ['showError']),
  },
}
</script>
