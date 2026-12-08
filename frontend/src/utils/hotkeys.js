// Atajos de teclado globales. AppLayout los registra en mounted y los quita
// en beforeUnmount.
//
//   this._hotkeys = registerHotkeys({ F2: fn, F9: fn, Escape: fn })
//   unregisterHotkeys(this._hotkeys)

export function registerHotkeys(handlers) {
  const listener = (event) => {
    const handler = handlers[event.key]
    if (handler) handler(event)
  }
  window.addEventListener('keydown', listener)
  return listener
}

export function unregisterHotkeys(listener) {
  if (listener) window.removeEventListener('keydown', listener)
}
