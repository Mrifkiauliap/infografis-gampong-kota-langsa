<script setup lang="ts">
import {
  ChevronsDownUp,
  ChevronsUpDown,
  Eye,
  EyeOff,
  Layers,
  PencilRuler,
  Search,
  X,
} from 'lucide-vue-next'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import LayerTreeBranch from '@/components/LayerTreeBranch.vue'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore, type BasemapId } from '@/stores/dashboard'
import { collectDescendantLayers } from '@/utils/spatial'

const props = defineProps<{
  readOnly?: boolean
  embedded?: boolean
}>()

const auth = useAuthStore()
const store = useDashboardStore()

const rawSearchQuery = ref('')
const debouncedSearchQuery = ref('')
let layerSearchTimer: number | undefined

function clearLayerSearchTimer() {
  if (layerSearchTimer !== undefined) {
    window.clearTimeout(layerSearchTimer)
    layerSearchTimer = undefined
  }
}

watch(rawSearchQuery, (val) => {
  clearLayerSearchTimer()
  const trimmed = val.trim()
  if (!trimmed) {
    debouncedSearchQuery.value = ''
    return
  }
  layerSearchTimer = window.setTimeout(() => {
    debouncedSearchQuery.value = val
  }, 500)
})

function resetLayerSearch() {
  clearLayerSearchTimer()
  rawSearchQuery.value = ''
  debouncedSearchQuery.value = ''
}

onBeforeUnmount(() => {
  clearLayerSearchTimer()
})

const allExpanded = ref(true)
const expandSignal = ref({ expanded: true, tick: 0 })

const canOpenStudio = computed(
  () => !props.readOnly && auth.hasAnyPermission('features:write', 'layers:manage'),
)

const totalLayersCount = computed(() => store.allLayers.length)
const visibleLayersCount = computed(() => store.visibleLayerSlugs.size)
const allVisible = computed(
  () => totalLayersCount.value > 0 && visibleLayersCount.value >= totalLayersCount.value,
)
const noneVisible = computed(() => visibleLayersCount.value === 0)

const hasSearchResults = computed(() => {
  const q = debouncedSearchQuery.value.trim().toLowerCase()
  if (!q) return true
  return store.categoryTree.some(
    (node) =>
      node.nama.toLowerCase().includes(q) ||
      collectDescendantLayers(node).some((l) => l.nama.toLowerCase().includes(q)),
  )
})

function toggleExpandAll() {
  allExpanded.value = !allExpanded.value
  expandSignal.value = {
    expanded: allExpanded.value,
    tick: expandSignal.value.tick + 1,
  }
}

const basemapOptions: Array<{ id: BasemapId; label: string }> = [
  { id: 'google_hybrid', label: 'Google Satelit Hibrida (Jalan & Label)' },
  { id: 'google_sat', label: 'Google Citra Satelit Murni' },
  { id: 'esri_sat', label: 'Esri World Imagery' },
  { id: 'osm', label: 'OpenStreetMap Standar' },
  { id: 'topo', label: 'Peta Topografi (OpenTopoMap)' },
]
</script>

<template>
  <aside
    :class="[
      embedded
        ? 'flex w-full flex-col bg-white'
        : 'flex h-full w-full shrink-0 flex-col border-r border-[#DCE4EE] bg-white lg:w-[304px]',
    ]"
  >
    <div class="space-y-2.5 border-b border-[#DCE4EE] bg-[#F8FAFC] px-3.5 py-3">
      <div v-if="!embedded" class="flex items-center justify-between gap-2">
        <div class="flex min-w-0 items-center gap-2">
          <div class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg bg-[#0B1F3A] text-[#F3D78D]">
            <Layers class="h-3.5 w-3.5" />
          </div>
          <h2 class="truncate text-[11px] font-extrabold tracking-wider text-[#0B1F3A] uppercase">
            Legenda &amp; Lapisan Peta
          </h2>
        </div>
        <span
          :class="[
            'font-mono-tabular shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-bold',
            visibleLayersCount > 0
              ? 'border-[#BFE0F5] bg-[#F0F7FC] text-[#0E5A8A]'
              : 'border-[#DCE4EE] bg-white text-slate-500',
          ]"
        >
          {{ visibleLayersCount }}/{{ totalLayersCount }} Aktif
        </span>
      </div>

      <div class="relative">
        <Search class="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
        <input
          v-model="rawSearchQuery"
          type="text"
          placeholder="Cari indikator atau kategori..."
          class="gov-input py-1.5 pr-7 pl-8 text-xs"
        />
        <button
          v-if="rawSearchQuery"
          type="button"
          class="absolute top-1/2 right-2 -translate-y-1/2 text-slate-400 hover:text-slate-600"
          @click="resetLayerSearch"
        >
          <X class="h-3.5 w-3.5" />
        </button>
      </div>

      <!-- Bilah Aksi Cepat Tampilkan / Sembunyikan Semua & Lipat Grup -->
      <div class="flex items-center gap-1.5">
        <button
          type="button"
          :disabled="allVisible"
          title="Tampilkan semua lapisan indikator di peta"
          class="flex flex-1 items-center justify-center gap-1 rounded-lg border border-[#DCE4EE] bg-white px-2 py-1.5 text-[11px] font-bold text-[#0E5A8A] transition hover:border-[#BFE0F5] hover:bg-[#F0F7FC] disabled:cursor-not-allowed disabled:opacity-45 disabled:hover:bg-white"
          @click="store.setAllLayersVisible(true)"
        >
          <Eye class="h-3.5 w-3.5 shrink-0" />
          <span class="truncate">Tampilkan</span>
        </button>

        <button
          type="button"
          :disabled="noneVisible"
          title="Sembunyikan semua lapisan indikator dari peta"
          class="flex flex-1 items-center justify-center gap-1 rounded-lg border border-[#DCE4EE] bg-white px-2 py-1.5 text-[11px] font-bold text-slate-700 transition hover:border-red-200 hover:bg-red-50 hover:text-red-700 disabled:cursor-not-allowed disabled:opacity-45 disabled:hover:bg-white disabled:hover:text-slate-700"
          @click="store.setAllLayersVisible(false)"
        >
          <EyeOff class="h-3.5 w-3.5 shrink-0" />
          <span class="truncate">Sembunyikan</span>
        </button>

        <button
          type="button"
          :title="allExpanded ? 'Ciutkan semua grup kategori' : 'Bentangkan semua grup kategori'"
          class="flex h-[30px] w-[30px] shrink-0 items-center justify-center rounded-lg border border-[#DCE4EE] bg-white text-slate-600 transition hover:bg-[#F4F7FA] hover:text-[#0B1F3A]"
          @click="toggleExpandAll"
        >
          <ChevronsDownUp v-if="allExpanded" class="h-3.5 w-3.5" />
          <ChevronsUpDown v-else class="h-3.5 w-3.5" />
        </button>
      </div>
    </div>

    <div :class="[embedded ? 'space-y-3 px-4 py-3.5' : 'flex-1 space-y-3 overflow-y-auto px-3.5 py-3']">
      <!-- Hierarki Kategori & Indikator dari Backend -->
      <div v-if="hasSearchResults" class="space-y-2.5">
        <LayerTreeBranch
          v-for="node in store.categoryTree"
          :key="node.id"
          :node="node"
          :search-query="debouncedSearchQuery"
          :expand-signal="expandSignal"
        />
      </div>

      <div
        v-else
        class="rounded-xl border border-dashed border-[#CBD5E1] bg-[#F8FAFC] px-4 py-6 text-center text-xs text-slate-500"
      >
        <p class="font-bold text-slate-700">Indikator tidak ditemukan</p>
        <p class="mt-1 text-[11px]">Tidak ada kategori atau lapisan yang cocok dengan "{{ debouncedSearchQuery }}".</p>
        <button
          type="button"
          class="mt-2.5 text-[11px] font-bold text-[#0E5A8A] hover:underline"
          @click="resetLayerSearch"
        >
          Reset Pencarian
        </button>
      </div>

      <!-- Panduan Simbol Geometri -->
      <div class="space-y-1.5 rounded-xl border border-[#DCE4EE] bg-[#F8FAFC] p-3 text-[11px]">
        <div class="text-[10px] font-extrabold tracking-wide text-[#0B1F3A] uppercase">
          Simbol Jenis Geometri
        </div>
        <div class="flex items-center gap-2 text-slate-600">
          <span class="inline-block h-3 w-3 shrink-0 rounded-xs border border-emerald-700 bg-emerald-500/35" />
          <span>Area / Poligon (Mangrove, Lahan, Abrasi)</span>
        </div>
        <div class="flex items-center gap-2 text-slate-600">
          <span class="inline-block h-3 w-3 shrink-0 rounded-full bg-[#0E5A8A] ring-2 ring-sky-200" />
          <span>Titik Pinpoint (Fasilitas, Pantau, Evakuasi)</span>
        </div>
        <div class="flex items-center gap-2 text-slate-600">
          <span class="inline-block h-1 w-3.5 shrink-0 rounded-full bg-teal-600" />
          <span>Jalur / Garis (Jalan, Drainase, Evakuasi)</span>
        </div>
        <div class="flex items-center gap-2 text-slate-600">
          <span class="inline-block h-3 w-3 shrink-0 rounded-full bg-teal-600 ring-2 ring-[#C89B3C]" />
          <span>Titik Kumpul Evakuasi Utama (Sidodadi)</span>
        </div>
      </div>

      <!-- Tautan cepat Studio Digitasi Petugas -->
      <div
        v-if="canOpenStudio"
        class="rounded-xl border border-[#BFE0F5] border-l-4 border-l-[#0E5A8A] bg-[#F0F7FC] p-2.5"
      >
        <div class="mb-0.5 text-[11px] font-extrabold text-[#0B1F3A]">
          Studio Digitasi Spasial
        </div>
        <p class="mb-2 text-[11px] leading-snug text-slate-600">
          Plot poligon mangrove/abrasi, pinpoint fasilitas, atau jalur jalan &amp; drainase Kota Langsa.
        </p>
        <RouterLink
          to="/admin/peta-input"
          class="gov-btn-primary w-full py-1.5 text-xs font-bold"
        >
          <PencilRuler class="h-3.5 w-3.5" />
          <span>Buka Studio Digitasi Peta →</span>
        </RouterLink>
      </div>
    </div>

    <!-- Kontrol Transparansi & Basemap -->
    <div class="space-y-3 border-t border-[#DCE4EE] bg-[#F8FAFC] px-4 py-3.5">
      <div>
        <div class="mb-1.5 flex items-center justify-between text-[11px] font-bold text-slate-700">
          <span>Transparansi Lapisan</span>
          <span class="font-mono-tabular font-bold text-[#0E5A8A]">{{ Math.round(store.opacity * 100) }}%</span>
        </div>
        <input
          v-model.number="store.opacity"
          type="range"
          min="0.1"
          max="1"
          step="0.05"
          class="h-1.5 w-full cursor-pointer appearance-none rounded-lg bg-slate-200 accent-[#0E5A8A]"
        />
      </div>

      <div>
        <label class="gov-label">Peta Dasar (Basemap)</label>
        <select v-model="store.basemap" class="gov-select text-xs font-semibold">
          <option v-for="bm in basemapOptions" :key="bm.id" :value="bm.id">
            {{ bm.label }}
          </option>
        </select>
      </div>
    </div>
  </aside>
</template>
