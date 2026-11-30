<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { RouterView, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

function onSessionExpired() {
  auth.handleSessionExpired()
  void router.push({ name: 'login' })
}

onMounted(() => {
  window.addEventListener('auth:expired', onSessionExpired)
})

onBeforeUnmount(() => {
  window.removeEventListener('auth:expired', onSessionExpired)
})
</script>

<template>
  <RouterView />
</template>
