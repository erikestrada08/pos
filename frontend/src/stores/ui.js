import { defineStore } from 'pinia'
import { useSessionStore, SESSION_REQUIRED_CODE, LOCK_REASONS } from './session'

const THEME_KEY = 'pos-theme'
let toastTimer = null

/**
 * Estado de la interfaz: tema, aviso (toast), modal y panel lateral abiertos,
 * y "señales" para pedir acciones a componentes que no se conocen entre sí
 * (p. ej. el atajo F2 pide foco al buscador).
 */
export const useUiStore = defineStore('ui', {
  state: () => ({
    theme: document.documentElement.classList.contains('dark') ? 'dark' : 'light',
    toast: null, // { id, message, tone: 'success' | 'error' }
    modal: null, // 'payment' | null
    drawer: null, // 'openShift' | 'closeShift' | 'audit' | null
    searchFocusRequest: 0,
    modalSubmitRequest: 0,
  }),

  getters: {
    isDark: (state) => state.theme === 'dark',
    hasOverlay: (state) => Boolean(state.modal || state.drawer),
  },

  actions: {
    toggleTheme() {
      this.theme = this.isDark ? 'light' : 'dark'
      document.documentElement.classList.toggle('dark', this.isDark)
      try {
        localStorage.setItem(THEME_KEY, this.theme)
      } catch {
        // almacenamiento no disponible: el tema solo dura esta sesión
      }
    },

    showToast(message, tone = 'success') {
      this.toast = { id: Date.now(), message, tone }
      clearTimeout(toastTimer)
      toastTimer = setTimeout(() => {
        this.toast = null
      }, 2800)
    },

    /** Muestra el error como aviso. Si la sesión venció, bloquea en lugar de avisar. */
    showError(error) {
      if (error?.code === SESSION_REQUIRED_CODE) {
        useSessionStore().lock(LOCK_REASONS.expired)
        return
      }
      this.showToast(error?.message || String(error), 'error')
    },

    openModal(name) {
      this.drawer = null
      this.modal = name
    },
    closeModal() {
      this.modal = null
    },

    openDrawer(name) {
      this.modal = null
      this.drawer = name
    },
    closeDrawer() {
      this.drawer = null
    },

    /** Cierra lo que esté encima (modal o panel). Devuelve true si cerró algo. */
    closeOverlay() {
      if (this.modal) {
        this.modal = null
        return true
      }
      if (this.drawer) {
        this.drawer = null
        return true
      }
      return false
    },

    requestSearchFocus() {
      this.searchFocusRequest++
    },
    requestModalSubmit() {
      this.modalSubmitRequest++
    },
  },
})
