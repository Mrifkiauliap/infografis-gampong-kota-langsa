<script setup lang="ts">
import {
  Building2,
  LogIn,
  LogOut,
  MapPin,
  Search,
  Settings,
  ShieldAlert,
} from 'lucide-vue-next'
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'
import { NAMA_BULAN } from '@/utils/format'

const props = defineProps<{
  readOnly?: boolean
}>()

const emit = defineEmits<{
  (e: 'open-evacuation'): void
  (e: 'open-infrastructure'): void
  (e: 'open-admin'): void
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
    class="z-30 flex h-14 shrink-0 items-center justify-between gap-3 border-b border-slate-800 bg-slate-900 px-3 text-slate-100 shadow-md lg:px-4"
  >
    <div class="flex min-w-0 items-center gap-3">
      <div class="flex items-center gap-2">
        <div
          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-sky-600 font-extrabold text-white shadow-inner"
        >
          <MapPin class="h-4 w-4" />
        </div>
        <div class="hidden leading-tight sm:block">
          <div class="text-xs font-extrabold tracking-wide text-white">
            SISTEM INFOGRAFIS 5 GAMPONG
          </div>
          <div class="text-[10px] font-medium text-sky-300">
            Kota Langsa · PKM FST Universitas Samudra
          </div>
        </div>
      </div>

      <select
        :value="store.activeSlug"
        aria-label="Pilih Gampong Sasaran"
        class="max-w-[230px] rounded-lg border border-slate-700 bg-slate-800 px-2.5 py-1.5 text-xs font-bold text-white focus:border-sky-500 focus:outline-none"
        @change="onChangeVillage"
      >
        <option
          v-for="g in store.filteredGampongs"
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
          class="rounded-lg border border-slate-700 bg-slate-800 px-2 py-1.5 text-xs font-semibold text-slate-100 focus:border-sky-500 focus:outline-none"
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
          class="rounded-lg border border-slate-700 bg-slate-800 px-2 py-1.5 text-xs font-semibold text-slate-100 focus:border-sky-500 focus:outline-none"
          @change="onChangePeriod"
        >
          <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
        </select>
      </div>
    </div>

    <div class="hidden max-w-xs flex-1 xl:block">
      <div class="relative">
        <Search class="pointer-events-none absolute top-2 left-2.5 h-3.5 w-3.5 text-slate-400" />
        <input
          v-model="store.searchQuery"
          type="text"
          placeholder="Cari gampong atau kecamatan..."
          class="w-full rounded-lg border border-slate-700 bg-slate-800/90 py-1.5 pr-3 pl-8 text-xs text-slate-100 placeholder:text-slate-400 focus:border-sky-500 focus:outline-none"
        />
      </div>
    </div>

    <div class="flex shrink-0 items-center gap-1.5 lg:gap-2">
      <button
        type="button"
        class="flex items-center gap-1.5 rounded-lg border border-teal-600/50 bg-teal-700/90 px-2.5 py-1.5 text-xs font-bold text-white transition hover:bg-teal-600"
        @click="emit('open-evacuation')"
      >
        <ShieldAlert class="h-3.5 w-3.5" />
        <span class="hidden md:inline">Snapshot Evakuasi</span>
      </button>

      <button
        type="button"
        class="flex items-center gap-1.5 rounded-lg border border-orange-500/50 bg-orange-600/90 px-2.5 py-1.5 text-xs font-bold text-white transition hover:bg-orange-500"
        @click="emit('open-infrastructure')"
      >
        <Building2 class="h-3.5 w-3.5" />
        <span class="hidden md:inline">Rencana Infrastruktur</span>
      </button>

      <button
        v-if="canManageAny"
        type="button"
        class="flex items-center gap-1.5 rounded-lg bg-sky-600 px-2.5 py-1.5 text-xs font-bold text-white shadow transition hover:bg-sky-500"
        @click="emit('open-admin')"
      >
        <Settings class="h-3.5 w-3.5" />
        <span class="hidden sm:inline">Kelola Data</span>
      </button>

      <div
        v-if="auth.user && !props.readOnly"
        class="hidden items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-800 px-2 py-1 text-[11px] lg:flex"
      >
        <span class="font-bold text-sky-300">{{ auth.user.name }}</span>
        <span class="rounded bg-slate-700 px-1.5 py-0.5 text-[10px] font-semibold text-slate-200">
          {{ auth.user.role.name }}
        </span>
      </div>

      <span
        v-if="props.readOnly"
        class="hidden rounded-lg border border-emerald-600/50 bg-emerald-900/50 px-2 py-1 text-[10px] font-bold text-emerald-300 lg:inline-flex"
      >
        Mode Publik (Baca Saja)
      </span>

      <button
        v-if="!auth.isAuthenticated"
        type="button"
        title="Masuk sebagai Admin atau Operator"
        class="flex items-center gap-1.5 rounded-lg border border-sky-500/60 bg-sky-700 px-2.5 py-1.5 text-xs font-bold text-white transition hover:bg-sky-600"
        @click="router.push({ name: 'login' })"
      >
        <LogIn class="h-3.5 w-3.5" />
        <span class="hidden sm:inline">Masuk Admin</span>
      </button>

      <button
        v-else
        type="button"
        title="Keluar dari sistem"
        class="flex items-center gap-1 rounded-lg border border-slate-700 bg-slate-800 px-2 py-1.5 text-xs font-semibold text-slate-300 transition hover:border-red-500/60 hover:bg-red-600/20 hover:text-red-200"
        @click="emit('logout')"
      >
        <LogOut class="h-3.5 w-3.5" />
        <span class="hidden xl:inline">Keluar</span>
      </button>
    </div>
  </header>
</template>
