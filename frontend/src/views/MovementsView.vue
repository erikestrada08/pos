<template>
  <PageLayout title="Movimientos de caja">
    <div class="max-w-6xl mx-auto p-4 grid lg:grid-cols-[380px_minmax(0,1fr)] gap-4 items-start">
      <MovementForm />
      <MovementHistory />
    </div>
  </PageLayout>
</template>

<script>
import { mapActions } from 'pinia'
import { useMovementsStore } from '../stores/movements'
import { useUiStore } from '../stores/ui'
import PageLayout from '../layouts/PageLayout.vue'
import MovementForm from '../components/movements/MovementForm.vue'
import MovementHistory from '../components/movements/MovementHistory.vue'

export default {
  name: 'MovementsView',
  components: { PageLayout, MovementForm, MovementHistory },
  async mounted() {
    try {
      await this.load()
    } catch (error) {
      this.showError(error)
    }
  },
  methods: {
    ...mapActions(useMovementsStore, ['load']),
    ...mapActions(useUiStore, ['showError']),
  },
}
</script>
