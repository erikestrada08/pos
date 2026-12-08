// Presentation helpers and labels shared by several components.

/** 42 -> "#042" */
export function formatShiftNumber(shiftId) {
  return '#' + String(shiftId).padStart(3, '0')
}

/** ISO timestamp -> "11:20" (local time) */
export function formatTime(timestamp) {
  const moment = new Date(timestamp)
  return String(moment.getHours()).padStart(2, '0') + ':' + String(moment.getMinutes()).padStart(2, '0')
}

/** ISO timestamp -> "31/12/2026" (local date) */
export function formatDate(timestamp) {
  const moment = new Date(timestamp)
  const day = String(moment.getDate()).padStart(2, '0')
  const month = String(moment.getMonth() + 1).padStart(2, '0')
  return `${day}/${month}/${moment.getFullYear()}`
}

/** ("1000000001", 4, "•") -> "••••••0001"; texts no longer than the tail are shown whole. */
export function maskAllButLast(text, visibleTailLength, maskCharacter) {
  const hiddenLength = Math.max(0, text.length - visibleTailLength)
  return maskCharacter.repeat(hiddenLength) + text.slice(hiddenLength)
}

/** UI labels for the payment and refund methods the backend uses. */
export const PAYMENT_METHOD_LABELS = {
  cash: 'Efectivo',
  card: 'Datáfono',
  transfer: 'Transferencia',
  mixed: 'Mixto',
  exchange: 'Reposición',
}

export function paymentMethodLabel(paymentMethod) {
  return PAYMENT_METHOD_LABELS[paymentMethod] || paymentMethod
}

/** Product image colors (full literal classes so Tailwind can detect them). */
export const TONE_CLASSES = {
  amber: 'bg-amber-50 text-amber-600 dark:bg-amber-500/10 dark:text-amber-400',
  rose: 'bg-rose-50 text-rose-600 dark:bg-rose-500/10 dark:text-rose-400',
  yellow: 'bg-yellow-50 text-yellow-600 dark:bg-yellow-500/10 dark:text-yellow-400',
  sky: 'bg-sky-50 text-sky-600 dark:bg-sky-500/10 dark:text-sky-400',
  slate: 'bg-slate-100 text-slate-600 dark:bg-slate-500/10 dark:text-slate-300',
  teal: 'bg-teal-50 text-teal-600 dark:bg-teal-500/10 dark:text-teal-400',
  cyan: 'bg-cyan-50 text-cyan-600 dark:bg-cyan-500/10 dark:text-cyan-400',
  stone: 'bg-stone-100 text-stone-600 dark:bg-stone-500/10 dark:text-stone-300',
  violet: 'bg-violet-50 text-violet-600 dark:bg-violet-500/10 dark:text-violet-400',
  lime: 'bg-lime-50 text-lime-700 dark:bg-lime-500/10 dark:text-lime-400',
}

export function toneClass(tone) {
  return TONE_CLASSES[tone] || TONE_CLASSES.slate
}
