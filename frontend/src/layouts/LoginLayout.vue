<template>
  <Teleport to="body">
    <div class="fixed inset-0 z-[60] grid place-items-center p-4 bg-zinc-50 dark:bg-zinc-950">
      <div class="w-full max-w-sm">
        <div class="flex items-center justify-center gap-2 mb-6">
          <span class="w-3 h-3 rounded-sm bg-zinc-900 dark:bg-white"></span>
          <span class="font-semibold tracking-tight">{{ brandTitle }}</span>
        </div>
        <div :class="[card, 'p-6 space-y-5 shadow-sm']">
          <div
            v-if="lockMessage"
            class="flex items-center gap-2 text-sm rounded-lg px-3 py-2 bg-zinc-100 dark:bg-zinc-800 text-zinc-700 dark:text-zinc-300"
            role="status"
          >
            <AppIcon name="lock" size="w-4 h-4 shrink-0" />
            {{ lockMessage }}
          </div>
          <div v-else>
            <div class="text-lg font-semibold">Iniciar sesión</div>
            <div class="text-sm text-zinc-500 dark:text-zinc-400">Ingresa tu cédula y tu PIN de 4 dígitos</div>
          </div>
          <LoginForm />
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script>
import { mapState } from 'pinia'
import { useSessionStore } from '../stores/session'
import { useShiftStore } from '../stores/shift'
import { CARD } from '../utils/styles'
import AppIcon from '../components/base/AppIcon.vue'
import LoginForm from '../components/login/LoginForm.vue'

const BRAND_NAME = 'Distrisalsas del eje'

const LOCK_MESSAGES = {
  idle: 'Sesión bloqueada por inactividad',
  suspend: 'Sesión bloqueada por suspensión del equipo',
  expired: 'La sesión expiró, inicia sesión',
  manual: 'Sesión bloqueada',
}

/**
 * Capa de login a pantalla completa. Se pinta encima de AppLayout, que sigue
 * montado debajo: así el carrito, la vista y el turno no se pierden al bloquear.
 */
export default {
  name: 'LoginLayout',
  components: { AppIcon, LoginForm },
  emits: [],
  data() {
    return { card: CARD }
  },
  computed: {
    ...mapState(useSessionStore, ['lockReason']),
    ...mapState(useShiftStore, ['current']),
    lockMessage() {
      return LOCK_MESSAGES[this.lockReason] || ''
    },
    brandTitle() {
      return this.current ? `${BRAND_NAME} · ${this.current.registerName}` : BRAND_NAME
    },
  },
}
</script>
