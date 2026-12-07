<script setup lang="ts">
import {
  BarChart3,
  Building2,
  ChevronRight,
  Landmark,
  Layers,
  LogIn,
  LogOut,
  Map as MapIcon,
  MoreHorizontal,
  PencilRuler,
  Settings,
  ShieldAlert,
  UserCog,
} from 'lucide-vue-next'
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import AppFooter from '@/components/AppFooter.vue'
import AppHeader from '@/components/AppHeader.vue'
import EvacuationModal from '@/components/EvacuationModal.vue'
import GlobalSearchBox from '@/components/GlobalSearchBox.vue'
import InfographicModal from '@/components/InfographicModal.vue'
import InfrastructureModal from '@/components/InfrastructureModal.vue'
import LayerPanel from '@/components/LayerPanel.vue'
import MapCanvas from '@/components/MapCanvas.vue'
import MobileBottomSheet from '@/components/MobileBottomSheet.vue'
import ProfilePanel from '@/components/ProfilePanel.vue'
import SdgsDetailModal from '@/components/SdgsDetailModal.vue'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'
import { formatPeriode, NAMA_BULAN } from '@/utils/format'

const auth = useAuthStore()
const store = useDashboardStore()
const route = useRoute()
const router = useRouter()

const isReadOnly = computed(() => Boolean(route.meta.publicViewer) || !auth.isAuthenticated)

const canManageAny = computed(
  () =>
    !isReadOnly.value &&
    auth.hasAnyPermission(
      'gampong:write',
      'features:write',
      'layers:manage',
      'imports:run',
      'evacuation:write',
      'infrastructure:write',
      'users:manage',
      'roles:manage',
    ),
)

const canOpenStudio = computed(
  () => !isReadOnly.value && auth.hasAnyPermission('features:write', 'layers:manage'),
)

const years = computed(() => {
  const list = new Set<number>(store.bootstrap?.available_years ?? [2026])
  list.add(2026)
  list.add(2025)
  return Array.from(list).sort((a, b) => b - a)
})

const cursorCoords = ref<{ lat: number; lng: number } | null>(null)
const zoomLevel = ref(13)

const isSdgsOpen = ref(false)
const isEvacuationOpen = ref(false)
const isInfrastructureOpen = ref(false)
const mobileDrawer = ref<'none' | 'layers' | 'profile' | 'menu'>('none')

async function handlePeriodChange() {
  if (store.activeSlug) {
    await store.selectGampong(store.activeSlug, store.selectedYear, store.selectedMonth)
  }
}

async function handleLogout() {
  mobileDrawer.value = 'none'
  await auth.logout()
  await router.push({ name: 'public' })
}

onMounted(() => {
  void store.initDashboard()
})
</script>

<template>
  <div class="flex h-screen w-screen flex-col overflow-hidden bg-[#F4F7FA]">
    <AppHeader
      :read-only="isReadOnly"
      @open-evacuation="isEvacuationOpen = true"
      @open-infrastructure="isInfrastructureOpen = true"
      @logout="handleLogout"
    />

    <div
      v-if="store.errorMessage"
      class="flex items-center justify-between bg-red-600 px-4 py-2 text-xs font-bold text-white"
    >
      <span>{{ store.errorMessage }}</span>
      <button type="button" class="underline" @click="store.initDashboard()">Muat Ulang</button>
    </div>

    <div class="flex min-h-0 flex-1 flex-col overflow-hidden pb-[62px] lg:flex-row lg:pb-0">
      <div class="hidden h-full shrink-0 lg:flex">
        <LayerPanel :read-only="isReadOnly" />
      </div>

      <MapCanvas
        :read-only="isReadOnly"
        @cursor-move="cursorCoords = $event"
        @zoom-change="zoomLevel = $event"
      />

      <div class="hidden h-full shrink-0 lg:flex">
        <ProfilePanel
          :read-only="isReadOnly"
          @open-sdgs="isSdgsOpen = true"
          @open-evacuation="isEvacuationOpen = true"
          @open-infrastructure="isInfrastructureOpen = true"
        />
      </div>
    </div>

    <AppFooter :cursor-coords="cursorCoords" :zoom-level="zoomLevel" />

    <!-- Bottom Navigation Bar Mobile (< lg) -->
    <nav
      aria-label="Navigasi bawah peta"
      class="fixed inset-x-0 bottom-0 z-40 flex items-stretch border-t border-[#DCE4EE] bg-white/95 pt-1.5 shadow-[0_-4px_18px_rgba(11,31,58,0.08)] backdrop-blur-md safe-area-bottom lg:hidden"
    >
      <button
        type="button"
        :class="[
          'flex min-w-0 flex-1 flex-col items-center justify-center gap-1 px-1 py-1 text-[10px] font-bold transition',
          mobileDrawer === 'none' && !isEvacuationOpen ? 'text-[#0E5A8A]' : 'text-slate-500 hover:text-[#0B1F3A]',
        ]"
        @click="mobileDrawer = 'none'"
      >
        <div
          :class="[
            'flex h-7 w-10 items-center justify-center rounded-full transition',
            mobileDrawer === 'none' && !isEvacuationOpen ? 'bg-[#0E5A8A]/12 text-[#0E5A8A]' : '',
          ]"
        >
          <MapIcon class="h-4.5 w-4.5" />
        </div>
        <span class="max-w-full truncate leading-none">Peta</span>
      </button>

      <button
        type="button"
        :class="[
          'flex min-w-0 flex-1 flex-col items-center justify-center gap-1 px-1 py-1 text-[10px] font-bold transition',
          mobileDrawer === 'layers' ? 'text-[#0E5A8A]' : 'text-slate-500 hover:text-[#0B1F3A]',
        ]"
        @click="mobileDrawer = mobileDrawer === 'layers' ? 'none' : 'layers'"
      >
        <div
          :class="[
            'relative flex h-7 w-10 items-center justify-center rounded-full transition',
            mobileDrawer === 'layers' ? 'bg-[#0E5A8A]/12 text-[#0E5A8A]' : '',
          ]"
        >
          <Layers class="h-4.5 w-4.5" />
          <span
            v-if="store.visibleLayerSlugs.size > 0"
            class="tabular-nums absolute -top-0.5 right-1 flex h-4 min-w-4 items-center justify-center rounded-full bg-[#0E5A8A] px-1 text-[9px] font-extrabold text-white"
          >
            {{ store.visibleLayerSlugs.size }}
          </span>
        </div>
        <span class="max-w-full truncate leading-none">Lapisan</span>
      </button>

      <button
        type="button"
        :class="[
          'flex min-w-0 flex-1 flex-col items-center justify-center gap-1 px-1 py-1 text-[10px] font-bold transition',
          mobileDrawer === 'profile' ? 'text-[#0E5A8A]' : 'text-slate-500 hover:text-[#0B1F3A]',
        ]"
        @click="mobileDrawer = mobileDrawer === 'profile' ? 'none' : 'profile'"
      >
        <div
          :class="[
            'flex h-7 w-10 items-center justify-center rounded-full transition',
            mobileDrawer === 'profile' ? 'bg-[#0E5A8A]/12 text-[#0E5A8A]' : '',
          ]"
        >
          <Landmark class="h-4.5 w-4.5" />
        </div>
        <span class="max-w-full truncate leading-none">Profil</span>
      </button>

      <button
        type="button"
        :class="[
          'flex min-w-0 flex-1 flex-col items-center justify-center gap-1 px-1 py-1 text-[10px] font-bold transition',
          isEvacuationOpen ? 'text-[#0E5A8A]' : 'text-slate-500 hover:text-[#0B1F3A]',
        ]"
        @click="mobileDrawer = 'none'; isEvacuationOpen = true"
      >
        <div
          :class="[
            'flex h-7 w-10 items-center justify-center rounded-full transition',
            isEvacuationOpen ? 'bg-[#0E5A8A]/12 text-[#0E5A8A]' : '',
          ]"
        >
          <ShieldAlert class="h-4.5 w-4.5" />
        </div>
        <span class="max-w-full truncate leading-none">Evakuasi</span>
      </button>

      <button
        type="button"
        :class="[
          'flex min-w-0 flex-1 flex-col items-center justify-center gap-1 px-1 py-1 text-[10px] font-bold transition',
          mobileDrawer === 'menu' ? 'text-[#0E5A8A]' : 'text-slate-500 hover:text-[#0B1F3A]',
        ]"
        @click="mobileDrawer = mobileDrawer === 'menu' ? 'none' : 'menu'"
      >
        <div
          :class="[
            'flex h-7 w-10 items-center justify-center rounded-full transition',
            mobileDrawer === 'menu' ? 'bg-[#0E5A8A]/12 text-[#0E5A8A]' : '',
          ]"
        >
          <MoreHorizontal class="h-4.5 w-4.5" />
        </div>
        <span class="max-w-full truncate leading-none">Lainnya</span>
      </button>
    </nav>

    <!-- Bottom Sheet Lapisan & Legenda -->
    <MobileBottomSheet
      :open="mobileDrawer === 'layers'"
      title="Legenda & Lapisan Peta"
      :subtitle="`${store.visibleLayerSlugs.size} indikator sedang ditampilkan`"
      @close="mobileDrawer = 'none'"
    >
      <LayerPanel :read-only="isReadOnly" embedded />
    </MobileBottomSheet>

    <!-- Bottom Sheet Profil Wilayah Gampong -->
    <MobileBottomSheet
      :open="mobileDrawer === 'profile'"
      :title="store.activeGampong?.nama || 'Profil Wilayah Gampong'"
      :subtitle="`Periode ${formatPeriode(store.selectedYear, store.selectedMonth)}`"
      @close="mobileDrawer = 'none'"
    >
      <ProfilePanel
        :read-only="isReadOnly"
        embedded
        @open-sdgs="mobileDrawer = 'none'; isSdgsOpen = true"
        @open-evacuation="mobileDrawer = 'none'; isEvacuationOpen = true"
        @open-infrastructure="mobileDrawer = 'none'; isInfrastructureOpen = true"
      />
    </MobileBottomSheet>

    <!-- Bottom Sheet Menu Aplikasi Viewer -->
    <MobileBottomSheet
      :open="mobileDrawer === 'menu'"
      title="Menu Aplikasi"
      :subtitle="auth.user ? `${auth.user.name} • ${auth.user.role.name}` : 'Portal Geospasial Kota Langsa'"
      @close="mobileDrawer = 'none'"
    >
      <div class="space-y-5 px-4 py-4">
        <div class="space-y-2.5 rounded-2xl border border-[#DCE4EE] bg-[#F8FAFC] p-3.5">
          <div class="text-[10px] font-extrabold tracking-wider text-slate-400 uppercase">
            Filter Periode &amp; Pencarian
          </div>

          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="gov-label">Bulan</label>
              <select
                v-model.number="store.selectedMonth"
                class="gov-select text-xs font-semibold"
                @change="handlePeriodChange"
              >
                <option v-for="(label, idx) in NAMA_BULAN" :key="idx" :value="idx">
                  {{ label }}
                </option>
              </select>
            </div>
            <div>
              <label class="gov-label">Tahun</label>
              <select
                v-model.number="store.selectedYear"
                class="gov-select font-mono-tabular text-xs font-semibold"
                @change="handlePeriodChange"
              >
                <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
              </select>
            </div>
          </div>

          <GlobalSearchBox
            variant="light"
            inline-dropdown
            @select="mobileDrawer = 'none'"
          />
        </div>

        <div class="space-y-2">
          <div class="px-1 text-[10px] font-extrabold tracking-wider text-slate-400 uppercase">
            Layanan &amp; Informasi
          </div>
          <div class="divide-y divide-[#EEF2F7] overflow-hidden rounded-2xl border border-[#DCE4EE] bg-white">
            <button
              type="button"
              class="flex w-full items-center gap-3 px-3.5 py-3 text-left transition hover:bg-[#F8FAFC]"
              @click="mobileDrawer = 'none'; isEvacuationOpen = true"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-rose-50 text-rose-600">
                <ShieldAlert class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-[#0F172A]">Snapshot Evakuasi</div>
                <p class="mt-0.5 truncate text-xs text-slate-500">Rute aman menuju titik kumpul Sidodadi</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-slate-400" />
            </button>

            <button
              type="button"
              class="flex w-full items-center gap-3 px-3.5 py-3 text-left transition hover:bg-[#F8FAFC]"
              @click="mobileDrawer = 'none'; isInfrastructureOpen = true"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-orange-50 text-orange-600">
                <Building2 class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-[#0F172A]">Rencana Infrastruktur</div>
                <p class="mt-0.5 truncate text-xs text-slate-500">Daftar program pembangunan gampong</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-slate-400" />
            </button>

            <button
              type="button"
              class="flex w-full items-center gap-3 px-3.5 py-3 text-left transition hover:bg-[#F8FAFC]"
              @click="mobileDrawer = 'none'; isSdgsOpen = true"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600">
                <BarChart3 class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-[#0F172A]">Matriks SDGs Desa</div>
                <p class="mt-0.5 truncate text-xs text-slate-500">Detail capaian 18 tujuan periode aktif</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-slate-400" />
            </button>
          </div>
        </div>

        <div class="space-y-2">
          <div class="px-1 text-[10px] font-extrabold tracking-wider text-slate-400 uppercase">
            Akses Petugas &amp; Akun
          </div>
          <div class="divide-y divide-[#EEF2F7] overflow-hidden rounded-2xl border border-[#DCE4EE] bg-white">
            <RouterLink
              v-if="canManageAny"
              to="/admin"
              class="flex items-center gap-3 px-3.5 py-3 transition hover:bg-[#F8FAFC]"
              @click="mobileDrawer = 'none'"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-sky-50 text-[#0E5A8A]">
                <Settings class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-[#0F172A]">Dashboard Petugas</div>
                <p class="mt-0.5 truncate text-xs text-slate-500">Kelola data gampong, indikator &amp; RBAC</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-slate-400" />
            </RouterLink>

            <RouterLink
              v-if="canOpenStudio"
              to="/admin/peta-input"
              class="flex items-center gap-3 px-3.5 py-3 transition hover:bg-[#F8FAFC]"
              @click="mobileDrawer = 'none'"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-amber-50 text-amber-700">
                <PencilRuler class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-[#0F172A]">Studio Digitasi Peta</div>
                <p class="mt-0.5 truncate text-xs text-slate-500">Tambah &amp; ubah objek poligon, pin, garis</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-slate-400" />
            </RouterLink>

            <RouterLink
              v-if="auth.user && !isReadOnly"
              to="/admin/akun"
              class="flex items-center gap-3 px-3.5 py-3 transition hover:bg-[#F8FAFC]"
              @click="mobileDrawer = 'none'"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-teal-50 text-teal-700">
                <UserCog class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-[#0F172A]">Pengaturan Akun</div>
                <p class="mt-0.5 truncate text-xs text-slate-500">{{ auth.user.name }} • {{ auth.user.role.name }}</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-slate-400" />
            </RouterLink>

            <button
              v-if="!auth.isAuthenticated"
              type="button"
              class="flex w-full items-center gap-3 px-3.5 py-3 text-left transition hover:bg-[#F8FAFC]"
              @click="mobileDrawer = 'none'; router.push({ name: 'login' })"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-sky-50 text-[#0E5A8A]">
                <LogIn class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-[#0F172A]">Masuk Petugas / Admin</div>
                <p class="mt-0.5 truncate text-xs text-slate-500">Login untuk input data lapangan &amp; digitasi</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-slate-400" />
            </button>

            <button
              v-else
              type="button"
              class="flex w-full items-center gap-3 px-3.5 py-3 text-left transition hover:bg-red-50/70"
              @click="handleLogout"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-red-50 text-red-600">
                <LogOut class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-red-700">Keluar</div>
                <p class="mt-0.5 truncate text-xs text-slate-500">Akhiri sesi login perangkat ini</p>
              </div>
              <ChevronRight class="h-4.5 w-4.5 shrink-0 text-red-300" />
            </button>
          </div>
        </div>
      </div>
    </MobileBottomSheet>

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
  </div>
</template>
