// Clases de Tailwind compartidas (literales completos para que Tailwind las detecte).

export const CARD = 'bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-xl'

export const LINE = 'border-zinc-200 dark:border-zinc-800'

export const LABEL = 'text-xs font-medium text-zinc-500 dark:text-zinc-400'

/** Campo de texto sin ancho, altura ni tamaño de letra: se completan con w-* e INPUT_HEIGHTS. */
export const INPUT =
  'px-3 rounded-lg border border-zinc-200 dark:border-zinc-700 bg-white dark:bg-zinc-950 ' +
  'placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-emerald-500/30 focus:border-emerald-500 ' +
  'disabled:opacity-50'

export const INPUT_HEIGHTS = {
  sm: 'h-9 text-sm',
  md: 'h-10 text-sm',
  lg: 'h-11 text-sm',
  lgx: 'h-11 text-base',
  xl: 'h-12 text-lg',
}
