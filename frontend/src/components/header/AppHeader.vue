<template>
  <header
    class="h-14 shrink-0 flex items-center gap-3 px-4 border-b border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900"
  >
    <span class="font-semibold tracking-tight">Distrisalsas del eje</span>
    <span class="h-5 w-px bg-zinc-200 dark:bg-zinc-800"></span>
    <ShiftStatus />
    <div class="flex-1"></div>
    <nav class="flex items-center gap-1">
      <BaseButton
        v-for="link in links"
        :key="link.to"
        size="sm"
        :variant="$route.path === link.to ? 'active' : 'plain'"
        :icon="link.icon"
        :disabled="!isOpen"
        :title="link.label"
        @click="$router.push(link.to)"
      >
        <span class="hidden md:inline">{{ link.label }}</span>
      </BaseButton>
    </nav>
    <ShiftToggleButton />
    <span class="h-5 w-px bg-zinc-200 dark:bg-zinc-800"></span>
    <ThemeToggle />
    <UserBadge />
  </header>
</template>

<script>
import { mapState } from 'pinia'
import { useShiftStore } from '../../stores/shift'
import BaseButton from '../base/BaseButton.vue'
import ShiftStatus from './ShiftStatus.vue'
import ShiftToggleButton from './ShiftToggleButton.vue'
import ThemeToggle from './ThemeToggle.vue'
import UserBadge from './UserBadge.vue'

export default {
  name: 'AppHeader',
  components: { BaseButton, ShiftStatus, ShiftToggleButton, ThemeToggle, UserBadge },
  data() {
    return {
      links: [
        { to: '/movimientos', icon: 'swap', label: 'Ingresos/Egresos' },
        { to: '/devoluciones', icon: 'undo', label: 'Devolución' },
      ],
    }
  },
  computed: {
    ...mapState(useShiftStore, ['isOpen']),
  },
}
</script>
