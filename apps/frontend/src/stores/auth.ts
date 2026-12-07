import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { api, clearTokens, getStoredTokens } from '@/services/api'
import type { AuthUser } from '@/types/api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<AuthUser | null>(null)
  const initialized = ref(false)
  const loading = ref(false)
  const errorMessage = ref('')

  const isAuthenticated = computed(() => user.value !== null)
  const permissions = computed(() => user.value?.permissions ?? [])

  function hasPermission(code: string): boolean {
    return permissions.value.includes(code)
  }

  function hasAnyPermission(...codes: string[]): boolean {
    return codes.some((c) => permissions.value.includes(c))
  }

  async function hydrateSession() {
    if (initialized.value) return
    const { accessToken } = getStoredTokens()
    if (!accessToken) {
      initialized.value = true
      return
    }
    try {
      user.value = await api.me()
    } catch {
      clearTokens()
      user.value = null
    } finally {
      initialized.value = true
    }
  }

  async function login(email: string, password: string) {
    loading.value = true
    errorMessage.value = ''
    try {
      const payload = await api.login(email, password)
      user.value = payload.user
      initialized.value = true
    } catch (err) {
      errorMessage.value = err instanceof Error ? err.message : 'Gagal masuk ke sistem'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function updateProfile(payload: { name: string; email: string }) {
    const updated = await api.updateProfile(payload)
    user.value = updated
    return updated
  }

  async function changePassword(payload: { current_password: string; new_password: string }) {
    await api.changePassword(payload)
    clearTokens()
    user.value = null
  }

  async function logoutAllDevices() {
    try {
      await api.logoutAllDevices()
    } finally {
      user.value = null
    }
  }

  async function logout() {
    try {
      await api.logout()
    } finally {
      user.value = null
    }
  }

  function handleSessionExpired() {
    clearTokens()
    user.value = null
  }

  return {
    user,
    initialized,
    loading,
    errorMessage,
    isAuthenticated,
    permissions,
    hasPermission,
    hasAnyPermission,
    hydrateSession,
    login,
    updateProfile,
    changePassword,
    logoutAllDevices,
    logout,
    handleSessionExpired,
  }
})
