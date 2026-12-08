import { defineStore } from 'pinia'
import { login, getSession, touchSession, logout, onSessionLocked } from '../services/backend'

export const SESSION_REQUIRED_CODE = 'AUTH_SESSION_REQUIRED'

/** Motivos de bloqueo que conoce la pantalla de login. */
export const LOCK_REASONS = {
  idle: 'idle',
  suspend: 'suspend',
  expired: 'expired',
  manual: 'manual',
}

const TOUCH_INTERVAL_MS = 30 * 1000
const DEFAULT_IDLE_TIMEOUT_MINUTES = 5
const LAST_DOCUMENT_NUMBER_KEY = 'pos-last-document-number'

/** Última cédula que entró con éxito, para sugerirla en el login. */
function readLastDocumentNumber() {
  try {
    return localStorage.getItem(LAST_DOCUMENT_NUMBER_KEY) || ''
  } catch {
    return ''
  }
}

// Fuera del state a propósito: cambia seguido y no debe disparar reactividad.
let lastTouchAt = 0

/**
 * Sesión del usuario que opera el POS: quién es, sus permisos y cuánto tiempo
 * de inactividad se permite. Bloquear solo cambia este store; el carrito, el
 * turno y la vista siguen intactos.
 */
export const useSessionStore = defineStore('session', {
  state: () => ({
    user: null, // { id, fullName, initials, roleName }
    permissions: [], // ['sale.create', ...]
    idleTimeoutMinutes: DEFAULT_IDLE_TIMEOUT_MINUTES,
    lockOnSuspend: true,
    lockReason: null, // 'idle' | 'suspend' | 'expired' | 'manual' | null
    lastDocumentNumber: readLastDocumentNumber(),
  }),

  getters: {
    isAuthenticated: (state) => Boolean(state.user),
    hasPermission: (state) => (permissionCode) => Boolean(state.user) && state.permissions.includes(permissionCode),
  },

  actions: {
    applySession(session) {
      this.user = session.user
      this.permissions = session.permissions || []
      this.idleTimeoutMinutes = session.idleTimeoutMinutes || DEFAULT_IDLE_TIMEOUT_MINUTES
      this.lockOnSuspend = Boolean(session.lockOnSuspend)
      this.lockReason = null
      lastTouchAt = Date.now()
    },

    clearSession(reason) {
      this.user = null
      this.permissions = []
      this.lockReason = reason
    },

    async login({ documentNumber, pin }) {
      const session = await login({ documentNumber, pin })
      this.applySession(session)
      this.rememberDocumentNumber(documentNumber)
    },

    rememberDocumentNumber(documentNumber) {
      this.lastDocumentNumber = documentNumber
      try {
        localStorage.setItem(LAST_DOCUMENT_NUMBER_KEY, documentNumber)
      } catch {
        // almacenamiento no disponible: la sugerencia solo dura esta ejecución
      }
    },

    /** Al arrancar o recargar el frontend: retoma la sesión del backend si sigue vigente. */
    async restore() {
      try {
        this.applySession(await getSession())
      } catch (error) {
        if (error.code !== SESSION_REQUIRED_CODE) throw error
        this.clearSession(null)
      }
    },

    /** Bloquea la pantalla y cierra la sesión en el backend. Si ya está bloqueada, no cambia el motivo. */
    async lock(reason) {
      if (!this.isAuthenticated) return
      this.clearSession(reason)
      try {
        await logout()
      } catch {
        // el backend ya no tiene sesión: no hay nada más que cerrar
      }
    },

    /** Escucha los bloqueos que decide el backend (suspensión). Devuelve la función para dejar de escuchar. */
    watchBackendLocks() {
      return onSessionLocked((reason) => this.lock(reason || LOCK_REASONS.suspend))
    },

    /** Avisa al backend que hubo actividad, como mucho una vez cada 30 s. */
    async touch() {
      if (!this.isAuthenticated || Date.now() - lastTouchAt < TOUCH_INTERVAL_MS) return
      lastTouchAt = Date.now()
      try {
        await touchSession()
      } catch (error) {
        if (error.code === SESSION_REQUIRED_CODE) await this.lock(LOCK_REASONS.expired)
      }
    },
  },
})
