<template>
  <div class="h-full flex">
    <section class="flex-1 min-w-0 flex flex-col">
      <slot />
    </section>
    <aside
      class="w-[340px] xl:w-[380px] shrink-0 border-l border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 flex flex-col"
    >
      <slot name="aside" />
    </aside>
  </div>
</template>

<script>
/** Parte la venta en catálogo (izquierda) y carrito fijo (derecha). */
export default {
  name: 'SaleLayout',
}
</script>
