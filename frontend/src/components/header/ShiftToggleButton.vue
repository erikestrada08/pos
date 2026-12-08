<template>
  <BaseButton
    size="sm"
    :variant="isOpen ? 'ghost' : 'primary'"
    :icon="isOpen ? 'lock' : 'unlock'"
    class="font-medium"
    :disabled="!loaded"
    @click="openDrawer(isOpen ? 'closeShift' : 'openShift')"
  >
    <span class="hidden sm:inline">{{ isOpen ? 'Cerrar caja' : 'Abrir caja' }}</span>
  </BaseButton>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useShiftStore } from '../../stores/shift'
import { useUiStore } from '../../stores/ui'
import BaseButton from '../base/BaseButton.vue'

/** Un solo botón: abre el panel lateral de apertura o de cierre según el estado. */
export default {
  name: 'ShiftToggleButton',
  components: { BaseButton },
  computed: {
    ...mapState(useShiftStore, ['isOpen', 'loaded']),
  },
  methods: {
    ...mapActions(useUiStore, ['openDrawer']),
  },
}
</script>
