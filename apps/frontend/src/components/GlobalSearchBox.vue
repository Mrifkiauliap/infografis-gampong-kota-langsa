<script setup lang="ts">
import {
  ChevronRight,
  Compass,
  Layers,
  Loader2,
  MapPin,
  Search,
  Sparkles,
  X,
} from 'lucide-vue-next'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useDashboardStore } from '@/stores/dashboard'
import type { GeoJSONFeature } from '@/types/api'
import { scoreCandidateFields } from '@/utils/search'
import { geometryTypeLabel } from '@/utils/spatial'

const props = withDefaults(
  defineProps<{
    variant?: 'dark' | 'light'
    inlineDropdown?: boolean
    placeholder?: string
    debounceMs?: number
  }>(),
  {
    variant: 'light',
    inlineDropdown: false,
    placeholder: 'Cari gampong, kecamatan, indikator, atau lokasi...',
    debounceMs: 500,
  },
)

const emit = defineEmits<{
  (e: 'select'): void
}>()

const store = useDashboardStore()

const rootEl = ref<HTMLElement | null>(null)
const inputEl = ref<HTMLInputElement | null>(null)
const rawQuery = ref(store.searchQuery)
const debouncedQuery = ref(store.searchQuery)
const isTyping = ref(false)
const isFocused = ref(false)
const highlightedIndex = ref(0)

let debounceTimer: number | undefined

function clearDebounceTimer() {
  if (debounceTimer !== undefined) {
    window.clearTimeout(debounceTimer)
    debounceTimer = undefined
  }
}

watch(rawQuery, (val) => {
  clearDebounceTimer()
  const trimmed = val.trim()
  if (!trimmed) {
    debouncedQuery.value = ''
    store.searchQuery = ''
    isTyping.value = false
    highlightedIndex.value = 0
    return
  }

  isTyping.value = true
  debounceTimer = window.setTimeout(() => {
    debouncedQuery.value = trimmed
    store.searchQuery = trimmed
    isTyping.value = false
    highlightedIndex.value = 0
  }, props.debounceMs)
})

watch(
  () => store.searchQuery,
  (external) => {
    if (external === '' && rawQuery.value !== '') {
      clearDebounceTimer()
      rawQuery.value = ''
      debouncedQuery.value = ''
      isTyping.value = false
    }
  },
)

type SuggestionItem =
  | {
      id: string
      kind: 'gampong'
      title: string
      subtitle: string
      badge?: string
      slug: string
      score: number
    }
  | {
      id: string
      kind: 'layer'
      title: string
      subtitle: string
      colorHex: string
      slug: string
      isActive: boolean
      score: number
    }
  | {
      id: string
      kind: 'feature'
      title: string
      subtitle: string
      colorHex: string
      layerSlug: string
      feature: GeoJSONFeature
      score: number
    }

const trimmedQuery = computed(() => debouncedQuery.value.trim())

const gampongSuggestions = computed<SuggestionItem[]>(() => {
  if (!trimmedQuery.value) {
    return store.gampongs.slice(0, 5).map((g) => ({
      id: `g-${g.slug}`,
      kind: 'gampong',
      title: g.nama,
      subtitle: `Kec. ${g.kecamatan.nama}`,
      badge: g.is_evacuation_hub ? 'Titik Kumpul' : g.kategori,
      slug: g.slug,
      score: 100,
    }))
  }

  return store.gampongs
    .map((g) => ({
      item: g,
      score: scoreCandidateFields([g.nama, g.kecamatan.nama, g.kategori], trimmedQuery.value),
    }))
    .filter((entry) => entry.score > 0)
    .sort((a, b) => b.score - a.score)
    .slice(0, 5)
    .map(({ item: g, score }) => ({
      id: `g-${g.slug}`,
      kind: 'gampong',
      title: g.nama,
      subtitle: `Kec. ${g.kecamatan.nama}`,
      badge: g.is_evacuation_hub ? 'Titik Kumpul' : g.kategori,
      slug: g.slug,
      score,
    }))
})

const layerSuggestions = computed<SuggestionItem[]>(() => {
  if (!trimmedQuery.value) return []
  return store.allLayers
    .map((layer) => ({
      item: layer,
      score: scoreCandidateFields([layer.nama, layer.description], trimmedQuery.value),
    }))
    .filter((entry) => entry.score > 0)
    .sort((a, b) => b.score - a.score)
    .slice(0, 5)
    .map(({ item: layer, score }) => ({
      id: `l-${layer.slug}`,
      kind: 'layer',
      title: layer.nama,
      subtitle: geometryTypeLabel(layer.geometry_type),
      colorHex: layer.color_hex,
      slug: layer.slug,
      isActive: store.visibleLayerSlugs.has(layer.slug),
      score,
    }))
})

const featureSuggestions = computed<SuggestionItem[]>(() => {
  if (!trimmedQuery.value) return []
  const matches: SuggestionItem[] = []
  const layerMap = new Map(store.allLayers.map((l) => [l.slug, l]))

  for (const [layerSlug, collection] of Object.entries(store.layerFeatures)) {
    const layer = layerMap.get(layerSlug)
    for (let idx = 0; idx < collection.features.length; idx++) {
      const feat = collection.features[idx]
      if (!feat) continue
      const propsObj = feat.properties ?? {}
      const nama = typeof propsObj.nama === 'string' ? propsObj.nama : ''
      const deskripsi = typeof propsObj.deskripsi === 'string' ? propsObj.deskripsi : ''
      const gampongSlug = typeof propsObj.gampong_slug === 'string' ? propsObj.gampong_slug : ''
      if (!nama && !deskripsi) continue

      const score = scoreCandidateFields([nama, deskripsi, gampongSlug], trimmedQuery.value)
      if (score > 0) {
        matches.push({
          id: `f-${layerSlug}-${String(propsObj.id ?? idx)}`,
          kind: 'feature',
          title: nama || layer?.nama || 'Lokasi Peta',
          subtitle: `${layer?.nama || layerSlug}${gampongSlug ? ` · ${gampongSlug}` : ''}`,
          colorHex: layer?.color_hex || '#0E5A8A',
          layerSlug,
          feature: feat,
          score,
        })
      }
    }
  }

  return matches.sort((a, b) => b.score - a.score).slice(0, 5)
})

const flatSuggestions = computed<SuggestionItem[]>(() => [
  ...gampongSuggestions.value,
  ...layerSuggestions.value,
  ...featureSuggestions.value,
])

const showPanel = computed(() => isFocused.value)

const quickHints = ['Sidodadi', 'Mangrove', 'Abrasi', 'Drainase']

async function chooseSuggestion(item: SuggestionItem) {
  isFocused.value = false
  if (item.kind === 'gampong') {
    await store.selectGampong(item.slug, store.selectedYear, store.selectedMonth)
  } else if (item.kind === 'layer') {
    await store.toggleLayer(item.slug, true)
  } else {
    await store.toggleLayer(item.layerSlug, true)
    store.selectedFeature = { layerSlug: item.layerSlug, feature: item.feature }
  }
  emit('select')
}

function clearSearch() {
  clearDebounceTimer()
  rawQuery.value = ''
  debouncedQuery.value = ''
  store.searchQuery = ''
  isTyping.value = false
  highlightedIndex.value = 0
  inputEl.value?.focus()
}

function applyQuickHint(hint: string) {
  clearDebounceTimer()
  rawQuery.value = hint
  debouncedQuery.value = hint
  store.searchQuery = hint
  isTyping.value = false
  highlightedIndex.value = 0
  isFocused.value = true
}

function handleKeydown(event: KeyboardEvent) {
  const total = flatSuggestions.value.length
  if (event.key === 'ArrowDown') {
    if (!showPanel.value) isFocused.value = true
    if (total > 0) {
      event.preventDefault()
      highlightedIndex.value = (highlightedIndex.value + 1) % total
    }
    return
  }

  if (event.key === 'ArrowUp') {
    if (total > 0 && showPanel.value) {
      event.preventDefault()
      highlightedIndex.value = (highlightedIndex.value - 1 + total) % total
    }
    return
  }

  if (event.key === 'Enter' && showPanel.value && total > 0) {
    const target = flatSuggestions.value[highlightedIndex.value] ?? flatSuggestions.value[0]
    if (target) {
      event.preventDefault()
      void chooseSuggestion(target)
    }
    return
  }

  if (event.key === 'Escape' && showPanel.value) {
    event.preventDefault()
    event.stopPropagation()
    isFocused.value = false
    inputEl.value?.blur()
  }
}

function handleOutsidePointerDown(event: PointerEvent) {
  const target = event.target as Node | null
  if (rootEl.value && target && !rootEl.value.contains(target)) {
    isFocused.value = false
  }
}

function globalIndexOf(id: string): number {
  return flatSuggestions.value.findIndex((entry) => entry.id === id)
}

onMounted(() => {
  document.addEventListener('pointerdown', handleOutsidePointerDown)
})

onBeforeUnmount(() => {
  clearDebounceTimer()
  document.removeEventListener('pointerdown', handleOutsidePointerDown)
})
</script>

<template>
  <div ref="rootEl" class="relative w-full">
    <div class="relative">
      <Search
        :class="[
          'pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2',
          variant === 'dark' ? 'text-slate-400' : 'text-slate-400',
        ]"
      />
      <input
        ref="inputEl"
        v-model="rawQuery"
        type="text"
        :placeholder="placeholder"
        autocomplete="off"
        role="combobox"
        aria-autocomplete="list"
        :aria-expanded="showPanel"
        :class="
          variant === 'dark'
            ? 'w-full rounded-lg border border-[#26456E] bg-[#132C4E]/85 py-1.5 pr-8 pl-8.5 text-xs text-slate-100 placeholder:text-slate-400 transition focus:border-[#C89B3C] focus:bg-[#132C4E] focus:outline-none'
            : 'gov-input py-2 pr-8 pl-8.5 text-xs'
        "
        @focus="isFocused = true"
        @keydown="handleKeydown"
      />

      <Loader2
        v-if="isTyping"
        class="pointer-events-none absolute top-1/2 right-2.5 h-3.5 w-3.5 -translate-y-1/2 animate-spin text-[#0E5A8A]"
      />
      <button
        v-else-if="rawQuery"
        type="button"
        title="Hapus pencarian"
        :class="[
          'absolute top-1/2 right-2 -translate-y-1/2 rounded p-0.5 transition',
          variant === 'dark'
            ? 'text-slate-400 hover:bg-white/10 hover:text-white'
            : 'text-slate-400 hover:bg-slate-100 hover:text-slate-700',
        ]"
        @click="clearSearch"
      >
        <X class="h-3.5 w-3.5" />
      </button>
    </div>

    <!-- Dropdown Rekomendasi & Perkiraan Hasil -->
    <div
      v-if="showPanel"
      :class="[
        inlineDropdown
          ? 'mt-2 max-h-72 overflow-y-auto rounded-2xl border border-[#DCE4EE] bg-white shadow-md'
          : 'absolute top-full left-0 z-[1100] mt-1.5 max-h-[380px] w-[min(92vw,360px)] overflow-y-auto rounded-2xl border border-[#DCE4EE] bg-white text-slate-800 shadow-[0_14px_34px_rgba(11,31,58,0.2)]',
      ]"
      role="listbox"
    >
      <!-- Status Debounce -->
      <div
        v-if="isTyping"
        class="flex items-center gap-2 border-b border-[#EEF2F7] bg-[#F8FAFC] px-3.5 py-2 text-[11px] font-medium text-slate-500"
      >
        <Loader2 class="h-3 w-3 animate-spin text-[#0E5A8A]" />
        <span>Mencari perkiraan cocok...</span>
      </div>

      <template v-if="flatSuggestions.length > 0">
        <!-- Grup 1: Gampong & Kecamatan -->
        <div v-if="gampongSuggestions.length > 0" class="p-1.5">
          <div class="px-2.5 py-1 text-[10px] font-extrabold tracking-wider text-slate-400 uppercase">
            {{ trimmedQuery ? 'Gampong & Kecamatan' : 'Rekomendasi Cepat Wilayah' }}
          </div>
          <button
            v-for="item in gampongSuggestions"
            :key="item.id"
            type="button"
            role="option"
            :aria-selected="globalIndexOf(item.id) === highlightedIndex"
            :class="[
              'flex w-full items-center gap-2.5 rounded-xl px-2.5 py-2 text-left transition',
              globalIndexOf(item.id) === highlightedIndex
                ? 'bg-[#F0F7FC] text-[#0B1F3A]'
                : 'hover:bg-[#F8FAFC]',
            ]"
            @mouseenter="highlightedIndex = globalIndexOf(item.id)"
            @click="chooseSuggestion(item)"
          >
            <div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-sky-50 text-[#0E5A8A]">
              <Compass class="h-3.5 w-3.5" />
            </div>
            <div class="min-w-0 flex-1">
              <div class="truncate text-xs font-bold text-[#0F172A]">{{ item.title }}</div>
              <div class="truncate text-[10px] text-slate-500">
                {{ item.subtitle }}
                <span v-if="item.kind === 'gampong' && item.badge" class="font-semibold text-[#0E5A8A]">
                  · {{ item.badge }}
                </span>
              </div>
            </div>
            <ChevronRight class="h-3.5 w-3.5 shrink-0 text-slate-400" />
          </button>
        </div>

        <!-- Grup 2: Indikator / Lapisan Peta -->
        <div
          v-if="layerSuggestions.length > 0"
          class="border-t border-[#EEF2F7] p-1.5"
        >
          <div class="px-2.5 py-1 text-[10px] font-extrabold tracking-wider text-slate-400 uppercase">
            Indikator &amp; Lapisan Peta
          </div>
          <button
            v-for="item in layerSuggestions"
            :key="item.id"
            type="button"
            role="option"
            :aria-selected="globalIndexOf(item.id) === highlightedIndex"
            :class="[
              'flex w-full items-center gap-2.5 rounded-xl px-2.5 py-2 text-left transition',
              globalIndexOf(item.id) === highlightedIndex
                ? 'bg-[#F0F7FC] text-[#0B1F3A]'
                : 'hover:bg-[#F8FAFC]',
            ]"
            @mouseenter="highlightedIndex = globalIndexOf(item.id)"
            @click="chooseSuggestion(item)"
          >
            <div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-amber-50 text-amber-700">
              <Layers class="h-3.5 w-3.5" />
            </div>
            <div class="min-w-0 flex-1">
              <div class="truncate text-xs font-bold text-[#0F172A]">{{ item.title }}</div>
              <div class="flex items-center gap-1.5 text-[10px] text-slate-500">
                <span
                  v-if="item.kind === 'layer'"
                  class="inline-block h-2 w-2 rounded-full"
                  :style="{ backgroundColor: item.colorHex }"
                />
                <span>{{ item.subtitle }}</span>
              </div>
            </div>
            <span
              v-if="item.kind === 'layer'"
              :class="[
                'shrink-0 rounded-full px-2 py-0.5 text-[9px] font-extrabold',
                item.isActive
                  ? 'bg-[#0E5A8A]/12 text-[#0E5A8A]'
                  : 'border border-[#DCE4EE] bg-white text-slate-600',
              ]"
            >
              {{ item.isActive ? 'Aktif' : 'Tampilkan' }}
            </span>
          </button>
        </div>

        <!-- Grup 3: Lokasi / Objek pada Peta -->
        <div
          v-if="featureSuggestions.length > 0"
          class="border-t border-[#EEF2F7] p-1.5"
        >
          <div class="px-2.5 py-1 text-[10px] font-extrabold tracking-wider text-slate-400 uppercase">
            Lokasi &amp; Objek di Peta
          </div>
          <button
            v-for="item in featureSuggestions"
            :key="item.id"
            type="button"
            role="option"
            :aria-selected="globalIndexOf(item.id) === highlightedIndex"
            :class="[
              'flex w-full items-center gap-2.5 rounded-xl px-2.5 py-2 text-left transition',
              globalIndexOf(item.id) === highlightedIndex
                ? 'bg-[#F0F7FC] text-[#0B1F3A]'
                : 'hover:bg-[#F8FAFC]',
            ]"
            @mouseenter="highlightedIndex = globalIndexOf(item.id)"
            @click="chooseSuggestion(item)"
          >
            <div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-emerald-50 text-emerald-700">
              <MapPin class="h-3.5 w-3.5" />
            </div>
            <div class="min-w-0 flex-1">
              <div class="truncate text-xs font-bold text-[#0F172A]">{{ item.title }}</div>
              <div class="truncate text-[10px] text-slate-500">{{ item.subtitle }}</div>
            </div>
            <ChevronRight class="h-3.5 w-3.5 shrink-0 text-slate-400" />
          </button>
        </div>
      </template>

      <!-- Empty state dengan saran cepat -->
      <div v-else class="space-y-2.5 px-4 py-4 text-center">
        <div class="text-xs font-bold text-slate-700">
          Tidak ada perkiraan yang cocok untuk "{{ trimmedQuery }}"
        </div>
        <div class="flex flex-wrap items-center justify-center gap-1.5">
          <span class="inline-flex items-center gap-1 text-[10px] font-semibold text-slate-400">
            <Sparkles class="h-3 w-3" /> Coba:
          </span>
          <button
            v-for="hint in quickHints"
            :key="hint"
            type="button"
            class="rounded-full border border-[#DCE4EE] bg-[#F8FAFC] px-2.5 py-0.5 text-[10px] font-bold text-[#0E5A8A] transition hover:border-[#0E5A8A]/40 hover:bg-[#F0F7FC]"
            @click="applyQuickHint(hint)"
          >
            {{ hint }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
