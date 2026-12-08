<template>
  <div v-if="user" class="flex items-center gap-2 text-sm">
    <span class="w-8 h-8 rounded-full bg-zinc-100 dark:bg-zinc-800 grid place-items-center text-xs font-semibold">
      {{ user.initials }}
    </span>
    <span class="hidden lg:inline" :title="user.roleName">{{ user.fullName }}</span>
    <BaseButton variant="plain" size="sm" icon="lock" title="Bloquear" @click="lockManually">
      <span class="hidden xl:inline">Bloquear</span>
    </BaseButton>
  </div>
</template>

<script>
import { mapState, mapActions } from 'pinia'
import { useSessionStore, LOCK_REASONS } from '../../stores/session'
import BaseButton from '../base/BaseButton.vue'

export default {
  name: 'UserBadge',
  components: { BaseButton },
  emits: [],
  computed: {
    ...mapState(useSessionStore, ['user']),
  },
  methods: {
    ...mapActions(useSessionStore, ['lock']),
    lockManually() {
      this.lock(LOCK_REASONS.manual)
    },
  },
}
</script>
