<template>
  <button
    type="button"
    class="w-9 h-9 grid place-items-center rounded-lg text-zinc-500 hover:bg-zinc-100 dark:hover:bg-zinc-800"
    :aria-label="isDark ? 'Cambiar a tema claro' : 'Cambiar a tema oscuro'"
    @click="toggleTheme"
  >
    <AppIcon :name="isDark ? 'sun' : 'moon'" />
  </button>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useUiStore } from '../../stores/ui'
import AppIcon from '../base/AppIcon.vue'

export default {
  name: 'ThemeToggle',
  components: { AppIcon },
  computed: {
    ...mapState(useUiStore, ['isDark']),
  },
  methods: {
    ...mapActions(useUiStore, ['toggleTheme']),
  },
}
</script>
