<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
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
const router = useRouter()

const cursorCoords = ref<{ lat: number; lng: number } | null>(null)
const zoomLevel = ref(13)

const isSdgsOpen = ref(false)
const isEvacuationOpen = ref(false)
const isInfrastructureOpen = ref(false)
const isAdminOpen = ref(false)

async function handleLogout() {
  await auth.logout()
  await router.push({ name: 'login' })
}

onMounted(() => {
  void store.initDashboard()
})
</script>

<template>
  <div class="flex h-screen w-screen flex-col overflow-hidden bg-slate-100">
    <AppHeader
      @open-evacuation="isEvacuationOpen = true"
      @open-infrastructure="isInfrastructureOpen = true"
      @open-admin="isAdminOpen = true"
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
      <LayerPanel />
      <MapCanvas
        @cursor-move="cursorCoords = $event"
        @zoom-change="zoomLevel = $event"
      />
      <ProfilePanel
        @open-sdgs="isSdgsOpen = true"
        @open-evacuation="isEvacuationOpen = true"
        @open-infrastructure="isInfrastructureOpen = true"
      />
    </div>

    <AppFooter :cursor-coords="cursorCoords" :zoom-level="zoomLevel" />

    <InfographicModal />
    <SdgsDetailModal :open="isSdgsOpen" @close="isSdgsOpen = false" />
    <EvacuationModal :open="isEvacuationOpen" @close="isEvacuationOpen = false" />
    <InfrastructureModal :open="isInfrastructureOpen" @close="isInfrastructureOpen = false" />
    <AdminModal :open="isAdminOpen" @close="isAdminOpen = false" />
  </div>
</template>
