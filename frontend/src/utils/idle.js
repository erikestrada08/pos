// Vigilancia de inactividad y de suspensión del equipo. AppLayout la arranca
// cuando hay sesión y la detiene al bloquear.
//
//   this.idleWatch = startIdleWatch({ idleTimeoutMinutes, lockOnSuspend, onIdle, onSuspend, onActivity })
//   stopIdleWatch(this.idleWatch)
//
// Los listeners solo anotan la hora de la última actividad (nada de timers ni
// reactividad por evento). Un único intervalo de 5 s decide qué hacer.

const CHECK_INTERVAL_MS = 5 * 1000
const CLOCK_JUMP_THRESHOLD_MS = 30 * 1000
const TOUCH_INTERVAL_MS = 30 * 1000
const MILLISECONDS_PER_MINUTE = 60 * 1000
const ACTIVITY_EVENTS = ['mousemove', 'keydown', 'pointerdown', 'wheel', 'touchstart']
const LISTENER_OPTIONS = { passive: true, capture: true }

export function startIdleWatch({ idleTimeoutMinutes, lockOnSuspend, onIdle, onSuspend, onActivity }) {
  const now = Date.now()
  const watch = { lastActivityAt: now, lastCheckAt: now, lastTouchAt: now, intervalId: null }
  watch.recordActivity = () => {
    watch.lastActivityAt = Date.now()
  }
  watch.resetClockOnVisible = () => {
    if (!document.hidden) watch.lastCheckAt = Date.now()
  }
  const options = { idleTimeoutMs: idleTimeoutMinutes * MILLISECONDS_PER_MINUTE, lockOnSuspend, onIdle, onSuspend, onActivity }
  for (const eventName of ACTIVITY_EVENTS) window.addEventListener(eventName, watch.recordActivity, LISTENER_OPTIONS)
  document.addEventListener('visibilitychange', watch.resetClockOnVisible)
  watch.intervalId = setInterval(() => checkActivity(watch, options), CHECK_INTERVAL_MS)
  return watch
}

function checkActivity(watch, { idleTimeoutMs, lockOnSuspend, onIdle, onSuspend, onActivity }) {
  const now = Date.now()
  const elapsedSinceLastCheck = now - watch.lastCheckAt
  watch.lastCheckAt = now
  // Con la ventana oculta el webview espacia los timers: ahí el backend se encarga de la suspensión.
  if (lockOnSuspend && !document.hidden && elapsedSinceLastCheck > CLOCK_JUMP_THRESHOLD_MS) return onSuspend()
  if (now - watch.lastActivityAt >= idleTimeoutMs) return onIdle()
  if (watch.lastActivityAt > watch.lastTouchAt && now - watch.lastTouchAt >= TOUCH_INTERVAL_MS) {
    watch.lastTouchAt = now
    onActivity()
  }
}

export function stopIdleWatch(watch) {
  if (!watch) return
  clearInterval(watch.intervalId)
  for (const eventName of ACTIVITY_EVENTS) window.removeEventListener(eventName, watch.recordActivity, LISTENER_OPTIONS)
  document.removeEventListener('visibilitychange', watch.resetClockOnVisible)
}
