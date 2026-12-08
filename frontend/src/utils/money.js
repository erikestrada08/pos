// Dinero en enteros: pesos colombianos sin decimales.

/** 42000 -> "$42.000"; -1500 -> "-$1.500" */
export function formatMoney(value) {
  const amount = Math.round(Number(value) || 0)
  const digits = String(Math.abs(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
  return (amount < 0 ? '-' : '') + '$' + digits
}

/** "$42.000" -> 42000. Ignora todo lo que no sea dígito; vacío -> 0. */
export function parseMoney(text) {
  return parseInt(String(text ?? '').replace(/\D/g, ''), 10) || 0
}

/** Formato corto para la barra de meta: 864000 -> "$864k", 1200000 -> "$1,2M". */
export function formatCompact(value) {
  const amount = Number(value) || 0
  const withDecimals = (number, decimals) => String(+number.toFixed(decimals)).replace('.', ',')
  if (amount >= 1e6) return '$' + withDecimals(amount / 1e6, 2) + 'M'
  if (amount >= 1e3) return '$' + withDecimals(amount / 1e3, 1) + 'k'
  return formatMoney(amount)
}
