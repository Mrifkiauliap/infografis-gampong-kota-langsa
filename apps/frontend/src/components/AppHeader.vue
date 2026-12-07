<script setup lang="ts">
import {
  Building2,
  Landmark,
  LogIn,
  LogOut,
  Settings,
  ShieldAlert,
} from 'lucide-vue-next'
import { computed } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import GlobalSearchBox from '@/components/GlobalSearchBox.vue'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'
import { NAMA_BULAN } from '@/utils/format'

const props = defineProps<{
  readOnly?: boolean
}>()

const emit = defineEmits<{
  (e: 'open-evacuation'): void
  (e: 'open-infrastructure'): void
  (e: 'logout'): void
}>()

const auth = useAuthStore()
const store = useDashboardStore()
const router = useRouter()

const canManageAny = computed(
  () =>
    !props.readOnly &&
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

const years = computed(() => {
  const list = new Set<number>(store.bootstrap?.available_years ?? [2026])
  list.add(2026)
  list.add(2025)
  return Array.from(list).sort((a, b) => b - a)
})

async function onChangeVillage(event: Event) {
  const slug = (event.target as HTMLSelectElement).value
  if (slug) {
    await store.selectGampong(slug, store.selectedYear, store.selectedMonth)
  }
}

async function onChangePeriod() {
  if (store.activeSlug) {
    await store.selectGampong(store.activeSlug, store.selectedYear, store.selectedMonth)
  }
}
</script>

<template>
  <header
    class="z-40 flex h-[60px] shrink-0 items-center justify-between gap-3 border-t-2 border-b border-t-[#C89B3C] border-b-[#1E3A5F] bg-[#0B1F3A] px-3 text-slate-100 shadow-sm lg:px-5"
  >
    <div class="flex min-w-0 items-center gap-3">
      <div class="flex items-center gap-2.5">
        <div
          class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-[#C89B3C]/40 bg-[#132C4E] text-[#F3D78D] shadow-inner"
        >
          <Landmark class="h-4.5 w-4.5" />
        </div>
        <div class="hidden leading-tight sm:block">
          <div class="text-xs font-extrabold tracking-wide text-white uppercase">
            Portal Geospasial Kota Langsa
          </div>
          <div class="hidden text-[10px] font-medium text-slate-300 2xl:block">
            Infografis 5 Gampong · PKM FST Universitas Samudra
          </div>
        </div>
      </div>

      <div class="hidden h-6 w-px bg-white/15 md:block" />

      <select
        :value="store.activeSlug"
        aria-label="Pilih Gampong Sasaran"
        class="min-w-0 flex-1 max-w-[210px] rounded-lg border border-[#26456E] bg-[#132C4E] px-2.5 py-1.5 text-xs font-bold text-white transition focus:border-[#C89B3C] focus:outline-none sm:flex-none sm:max-w-[185px] 2xl:max-w-[230px]"
        @change="onChangeVillage"
      >
        <option
          v-for="g in store.gampongs"
          :key="g.slug"
          :value="g.slug"
        >
          {{ g.nama }}{{ g.is_evacuation_hub ? ' ★ (Titik Kumpul)' : '' }}
        </option>
      </select>

      <div class="hidden items-center gap-1.5 md:flex">
        <select
          v-model.number="store.selectedMonth"
          aria-label="Pilih Bulan Rekap"
          class="rounded-lg border border-[#26456E] bg-[#132C4E] px-2.5 py-1.5 text-xs font-semibold text-slate-100 transition focus:border-[#C89B3C] focus:outline-none"
          @change="onChangePeriod"
        >
          <option
            v-for="(label, idx) in NAMA_BULAN"
            :key="idx"
            :value="idx"
          >
            {{ label }}
          </option>
        </select>

        <select
          v-model.number="store.selectedYear"
          aria-label="Pilih Tahun Rekap"
          class="font-mono-tabular rounded-lg border border-[#26456E] bg-[#132C4E] px-2.5 py-1.5 text-xs font-semibold text-slate-100 transition focus:border-[#C89B3C] focus:outline-none"
          @change="onChangePeriod"
        >
          <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
        </select>
      </div>
    </div>

    <div class="hidden min-w-[200px] max-w-sm flex-1 lg:block">
      <GlobalSearchBox variant="dark" />
    </div>

    <div class="flex shrink-0 items-center gap-1.5 lg:gap-2">
      <button
        type="button"
        class="hidden items-center gap-1.5 rounded-lg border border-white/15 bg-white/8 px-2.5 py-1.5 text-xs font-semibold text-slate-100 transition hover:border-white/25 hover:bg-white/15 lg:flex"
        @click="emit('open-evacuation')"
      >
        <ShieldAlert class="h-3.5 w-3.5 text-teal-300" />
        <span><span class="hidden 2xl:inline">Snapshot </span>Evakuasi</span>
      </button>

      <button
        type="button"
        class="hidden items-center gap-1.5 rounded-lg border border-white/15 bg-white/8 px-2.5 py-1.5 text-xs font-semibold text-slate-100 transition hover:border-white/25 hover:bg-white/15 lg:flex"
        @click="emit('open-infrastructure')"
      >
        <Building2 class="h-3.5 w-3.5 text-amber-300" />
        <span><span class="hidden 2xl:inline">Rencana </span>Infrastruktur</span>
      </button>

      <RouterLink
        v-if="canManageAny"
        to="/admin"
        class="flex items-center gap-1.5 rounded-lg border border-sky-400/35 bg-[#0E5A8A] px-2.5 py-1.5 text-xs font-bold text-white shadow-xs transition hover:bg-[#0A4770] sm:px-3"
      >
        <Settings class="h-3.5 w-3.5" />
        <span class="hidden lg:inline">Dashboard Petugas</span>
        <span class="lg:hidden">Studio</span>
      </RouterLink>

      <RouterLink
        v-if="auth.user && !props.readOnly"
        to="/admin/akun"
        title="Pengaturan Akun Saya"
        class="hidden items-center gap-1.5 rounded-lg border border-[#26456E] bg-[#132C4E] px-2.5 py-1 text-[11px] transition hover:border-[#C89B3C]/60 hover:bg-[#1B3A63] lg:flex"
      >
        <span class="font-bold text-slate-100">{{ auth.user.name }}</span>
        <span class="rounded bg-white/12 px-1.5 py-0.5 text-[10px] font-semibold text-[#F3D78D]">
          {{ auth.user.role.name }}
        </span>
      </RouterLink>

      <span
        v-if="props.readOnly"
        class="hidden rounded-lg border border-emerald-400/30 bg-emerald-500/15 px-2.5 py-1 text-[10px] font-bold text-emerald-200 lg:inline-flex"
      >
        Mode Publik (Baca Saja)
      </span>

      <button
        v-if="!auth.isAuthenticated"
        type="button"
        title="Masuk sebagai Petugas atau Admin"
        class="flex items-center gap-1.5 rounded-lg border border-[#C89B3C]/60 bg-[#0E5A8A] px-2.5 py-1.5 text-xs font-bold text-white transition hover:bg-[#0A4770] sm:px-3"
        @click="router.push({ name: 'login' })"
      >
        <LogIn class="h-3.5 w-3.5" />
        <span class="hidden sm:inline">Masuk Petugas</span>
        <span class="sm:hidden">Masuk</span>
      </button>

      <button
        v-else
        type="button"
        title="Keluar dari sistem"
        class="hidden items-center gap-1 rounded-lg border border-white/15 bg-white/8 px-2.5 py-1.5 text-xs font-semibold text-slate-300 transition hover:border-red-400/50 hover:bg-red-500/20 hover:text-red-200 lg:flex"
        @click="emit('logout')"
      >
        <LogOut class="h-3.5 w-3.5" />
        <span class="hidden xl:inline">Keluar</span>
      </button>
    </div>
  </header>
</template>
