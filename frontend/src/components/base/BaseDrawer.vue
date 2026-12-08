<template>
  <Teleport to="body">
    <div class="fixed inset-0 z-40 bg-zinc-950/40" @click.self="$emit('close')">
      <aside
        class="anim-slide absolute right-0 top-0 h-full w-full max-w-[480px] bg-white dark:bg-zinc-900 border-l border-zinc-200 dark:border-zinc-800 shadow-2xl flex flex-col"
        role="dialog"
        aria-modal="true"
      >
        <div class="h-16 shrink-0 px-5 flex items-center gap-3 border-b border-zinc-200 dark:border-zinc-800">
          <div class="flex-1 min-w-0">
            <h2 class="font-semibold leading-tight">{{ title }}</h2>
            <p class="text-xs text-zinc-500 mt-0.5"><slot name="subtitle">{{ subtitle }}</slot></p>
          </div>
          <button
            type="button"
            class="w-8 h-8 grid place-items-center rounded-md text-zinc-400 hover:bg-zinc-100 dark:hover:bg-zinc-800"
            aria-label="Cerrar"
            @click="$emit('close')"
          >
            <AppIcon name="x" />
          </button>
        </div>
        <div class="flex-1 overflow-y-auto p-5 space-y-5">
          <slot />
        </div>
        <div v-if="$slots.footer" class="shrink-0 p-4 border-t border-zinc-200 dark:border-zinc-800">
          <slot name="footer" />
        </div>
      </aside>
    </div>
  </Teleport>
</template>

<script>
import AppIcon from './AppIcon.vue'

/** Panel lateral que entra por la derecha, con título, cuerpo con scroll y pie. */
export default {
  name: 'BaseDrawer',
  components: { AppIcon },
  props: {
    title: { type: String, required: true },
    subtitle: { type: String, default: '' },
  },
  emits: ['close'],
}
</script>
