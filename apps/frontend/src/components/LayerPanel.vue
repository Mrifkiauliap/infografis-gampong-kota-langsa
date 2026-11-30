<script setup lang="ts">
import { Layers, SquareDashedMousePointer } from 'lucide-vue-next'
import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore, type BasemapId } from '@/stores/dashboard'

const props = defineProps<{
  readOnly?: boolean
}>()

const auth = useAuthStore()
const store = useDashboardStore()

const canWriteFeatures = computed(() => !props.readOnly && auth.hasPermission('features:write'))

const basemapOptions: Array<{ id: BasemapId; label: string }> = [
  { id: 'google_hybrid', label: 'Google Satelit Hibrida (Jalan & Label)' },
  { id: 'google_sat', label: 'Google Citra Satelit Murni' },
  { id: 'esri_sat', label: 'Esri World Imagery' },
  { id: 'osm', label: 'OpenStreetMap Standar' },
  { id: 'topo', label: 'Peta Topografi (OpenTopoMap)' },
]

function onToggle(slug: string, event: Event) {
  const checked = (event.target as HTMLInputElement).checked
  void store.toggleLayer(slug, checked)
}
</script>

<template>
  <aside
    class="flex h-full w-full shrink-0 flex-col border-r border-slate-200 bg-white lg:w-72"
  >
    <div class="flex items-center justify-between border-b border-slate-200 px-4 py-3">
      <div class="flex items-center gap-2">
        <Layers class="h-4 w-4 text-sky-600" />
        <h2 class="text-xs font-extrabold tracking-wider text-slate-800 uppercase">
          Lapisan Peta
        </h2>
      </div>
      <span class="rounded-full bg-sky-50 px-2 py-0.5 text-[10px] font-bold text-sky-700">
        {{ store.visibleLayerSlugs.size }} Aktif
      </span>
    </div>

    <div class="flex-1 space-y-4 overflow-y-auto px-4 py-3">
      <!-- Alat khusus Admin untuk mengotaki daerah abrasi -->
      <div
        v-if="canWriteFeatures"
        class="rounded-xl border border-red-200 bg-red-50/70 p-2.5"
      >
        <div class="mb-1.5 text-[11px] font-extrabold text-red-900">
          Alat Penandaan Abrasi Admin
        </div>
        <button
          type="button"
          :class="[
            'flex w-full items-center justify-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-bold transition',
            store.isDrawAbrasionMode
              ? 'bg-red-600 text-white shadow'
              : 'border border-red-300 bg-white text-red-700 hover:bg-red-100',
          ]"
          @click="store.isDrawAbrasionMode = !store.isDrawAbrasionMode"
        >
          <SquareDashedMousePointer class="h-3.5 w-3.5" />
          <span>
            {{
              store.isDrawAbrasionMode
                ? 'Sedang Mode Kotak (Drag di Peta)'
                : 'Gambar Kotak Abrasi di Peta'
            }}
          </span>
        </button>
        <p class="mt-1 text-[10px] leading-snug text-red-700">
          Klik lalu seret (drag) persegi panjang pada area terdampak abrasi di peta.
        </p>
      </div>

      <!-- Grup Kategori Layer dari Backend -->
      <div
        v-for="cat in store.bootstrap?.layer_categories || []"
        :key="cat.id"
        class="space-y-1.5"
      >
        <h3 class="text-[11px] font-extrabold tracking-wide text-slate-500 uppercase">
          {{ cat.nama }}
        </h3>
        <div class="space-y-1">
          <label
            v-for="layer in cat.layers"
            :key="layer.id"
            class="flex cursor-pointer items-center justify-between rounded-lg px-2 py-1.5 text-xs transition hover:bg-slate-50"
          >
            <div class="flex min-w-0 items-center gap-2">
              <input
                type="checkbox"
                :checked="store.visibleLayerSlugs.has(layer.slug)"
                class="h-3.5 w-3.5 rounded border-slate-300 text-sky-600 focus:ring-sky-500"
                @change="onToggle(layer.slug, $event)"
              />
              <span
                class="h-2.5 w-2.5 shrink-0 rounded-sm"
                :style="{ backgroundColor: layer.color_hex }"
              />
              <span class="truncate font-semibold text-slate-700">
                {{ layer.nama }}
              </span>
            </div>
            <span class="ml-1 shrink-0 text-[10px] font-medium text-slate-400">
              {{ store.layerFeatures[layer.slug]?.features?.length ?? 0 }}
            </span>
          </label>
        </div>
      </div>

      <!-- Legenda singkat -->
      <div class="rounded-xl border border-slate-200 bg-slate-50 p-3 text-[11px] space-y-1.5">
        <div class="font-extrabold text-slate-700">Legenda Khusus</div>
        <div class="flex items-center gap-2 text-slate-600">
          <span class="inline-block h-3 w-3 rounded-full bg-teal-600 ring-2 ring-teal-200" />
          <span>Titik Kumpul Evakuasi (Sidodadi)</span>
        </div>
        <div class="flex items-center gap-2 text-slate-600">
          <span class="inline-block h-3 w-3 rounded-sm border border-red-600 bg-red-500/30" />
          <span>Kotak Area Abrasi (Input Admin)</span>
        </div>
        <div class="flex items-center gap-2 text-slate-600">
          <span class="inline-block h-3 w-3 rounded-full bg-sky-600" />
          <span>Titik Pantau &amp; Identifikasi Kedalaman</span>
        </div>
      </div>
    </div>

    <!-- Kontrol Transparansi & Basemap -->
    <div class="space-y-3 border-t border-slate-200 bg-slate-50/80 px-4 py-3">
      <div>
        <div class="mb-1 flex items-center justify-between text-[11px] font-bold text-slate-700">
          <span>Transparansi Lapisan</span>
          <span class="font-mono text-sky-700">{{ Math.round(store.opacity * 100) }}%</span>
        </div>
        <input
          v-model.number="store.opacity"
          type="range"
          min="0.1"
          max="1"
          step="0.05"
          class="h-1.5 w-full cursor-pointer appearance-none rounded-lg bg-slate-200 accent-sky-600"
        />
      </div>

      <div>
        <label class="mb-1 block text-[11px] font-bold text-slate-700">
          Peta Dasar (Basemap)
        </label>
        <select
          v-model="store.basemap"
          class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs font-semibold text-slate-800 focus:border-sky-500 focus:outline-none"
        >
          <option v-for="bm in basemapOptions" :key="bm.id" :value="bm.id">
            {{ bm.label }}
          </option>
        </select>
      </div>
    </div>
  </aside>
</template>
