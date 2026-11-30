<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AdminModal from '@/components/AdminModal.vue'
import AppFooter from '@/components/AppFooter.vue'
import AppHeader from '@/components/AppHeader.vue'
import EvacuationModal from '@/components/EvacuationModal.vue'
import InfographicModal from '@/components/InfographicModal.vue'
import InfrastructureModal from '@/components/InfrastructureModal.vue'
import LayerPanel from '@/components/LayerPanel.vue'
import MapCanvas from '@/components/MapCanvas.vue'
import ProfilePanel from '@/components/ProfilePanel.vue'
import SdgsDetailModal from '@/components/SdgsDetailModal.vue'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'

const auth = useAuthStore()
const store = useDashboardStore()
const route = useRoute()
const router = useRouter()

const isReadOnly = computed(() => Boolean(route.meta.publicViewer) || !auth.isAuthenticated)

const cursorCoords = ref<{ lat: number; lng: number } | null>(null)
const zoomLevel = ref(13)

const isSdgsOpen = ref(false)
const isEvacuationOpen = ref(false)
const isInfrastructureOpen = ref(false)
const isAdminOpen = ref(false)

async function handleLogout() {
  await auth.logout()
  await router.push({ name: 'public' })
}

onMounted(() => {
  if (isReadOnly.value) {
    store.isDrawAbrasionMode = false
  }
  void store.initDashboard()
})
</script>

<template>
  <div class="flex h-screen w-screen flex-col overflow-hidden bg-slate-100">
    <AppHeader
      :read-only="isReadOnly"
      @open-evacuation="isEvacuationOpen = true"
      @open-infrastructure="isInfrastructureOpen = true"
      @open-admin="!isReadOnly && (isAdminOpen = true)"
      @logout="handleLogout"
    />

    <div
      v-if="store.errorMessage"
      class="flex items-center justify-between bg-red-600 px-4 py-2 text-xs font-bold text-white"
    >
      <span>{{ store.errorMessage }}</span>
      <button type="button" class="underline" @click="store.initDashboard()">Muat Ulang</button>
    </div>

    <div class="flex min-h-0 flex-1 flex-col overflow-y-auto lg:flex-row lg:overflow-hidden">
      <LayerPanel :read-only="isReadOnly" />
      <MapCanvas
        :read-only="isReadOnly"
        @cursor-move="cursorCoords = $event"
        @zoom-change="zoomLevel = $event"
      />
      <ProfilePanel
        :read-only="isReadOnly"
        @open-sdgs="isSdgsOpen = true"
        @open-evacuation="isEvacuationOpen = true"
        @open-infrastructure="isInfrastructureOpen = true"
      />
    </div>

    <AppFooter :cursor-coords="cursorCoords" :zoom-level="zoomLevel" />

    <InfographicModal />
    <SdgsDetailModal :open="isSdgsOpen" @close="isSdgsOpen = false" />
    <EvacuationModal
      :open="isEvacuationOpen"
      :read-only="isReadOnly"
      @close="isEvacuationOpen = false"
    />
    <InfrastructureModal
      :open="isInfrastructureOpen"
      :read-only="isReadOnly"
      @close="isInfrastructureOpen = false"
    />
    <AdminModal v-if="!isReadOnly" :open="isAdminOpen" @close="isAdminOpen = false" />
  </div>
</template>
