<script setup lang="ts">
import { Calendar, Compass, Droplets, Info, Ruler, ShieldAlert, X } from 'lucide-vue-next'
import { computed } from 'vue'
import ProtectedImage from '@/components/ProtectedImage.vue'
import { useDashboardStore } from '@/stores/dashboard'
import {
  calculatePolygonAreaSqMeters,
  calculatePolylineLengthMeters,
  formatArea,
  formatDistance,
  geometryTypeLabel,
} from '@/utils/spatial'

const store = useDashboardStore()

const active = computed(() => store.selectedFeature)
const props = computed(() => active.value?.feature.properties || {})
const layerMeta = computed(() =>
  store.allLayers.find((l) => l.slug === active.value?.layerSlug),
)

const parameters = computed(() => {
  const raw = props.value.parameter
  return Array.isArray(raw) ? (raw as Array<{ label: string; nilai: string }>) : []
})

const reservedKeys = new Set([
  'id',
  'nama',
  'deskripsi',
  'recorded_at',
  'gampong_slug',
  'attributes',
  'parameter',
  'media_id',
  'kedalaman_cm',
  'level_bahaya',
  'tingkat_abrasi',
  'status',
  'rekomendasi',
  'draw_mode',
  'is_evacuation_hub',
  'domain',
])

const customAttributes = computed(() => {
  const templates = layerMeta.value?.default_attributes || []
  const templateByKey = new Map(templates.map((t) => [t.key, t]))
  const items: Array<{ key: string; label: string; value: string }> = []

  for (const [k, v] of Object.entries(props.value)) {
    if (reservedKeys.has(k) || v === null || v === undefined || v === '') continue
    if (typeof v === 'object') continue
    const tpl = templateByKey.get(k)
    const label = tpl ? tpl.label : k.replace(/_/g, ' ')
    const unit = tpl?.unit ? ` ${tpl.unit}` : ''
    items.push({ key: k, label, value: `${String(v)}${unit}` })
  }
  return items
})

const geometryMeasurement = computed(() => {
  const geom = active.value?.feature.geometry
  if (!geom) return ''
  if (geom.type === 'LineString' && Array.isArray(geom.coordinates)) {
    const meters = calculatePolylineLengthMeters(geom.coordinates as Array<[number, number]>)
    return meters > 0 ? `Panjang Jalur: ${formatDistance(meters)}` : ''
  }
  if (geom.type === 'Polygon' && Array.isArray(geom.coordinates)) {
    const ring = (geom.coordinates as Array<Array<[number, number]>>)[0]
    if (ring && ring.length >= 3) {
      const sqm = calculatePolygonAreaSqMeters(ring)
      return sqm > 0 ? `Estimasi Luas Area: ${formatArea(sqm)}` : ''
    }
  }
  return ''
})

const mediaEndpoint = computed(() => {
  const id = props.value.media_id
  return id ? `/api/v1/media/${id}/file` : ''
})

function close() {
  store.selectedFeature = null
}
</script>

<template>
  <div
    v-if="active"
    class="fixed inset-0 z-50 flex items-center justify-center bg-[#0B1F3A]/65 p-4 backdrop-blur-xs"
  >
    <div
      class="flex max-h-[88vh] w-full max-w-xl flex-col overflow-hidden rounded-xl border border-[#DCE4EE] bg-white shadow-2xl"
    >
      <div class="flex items-start justify-between border-b-2 border-[#C89B3C] bg-[#0B1F3A] px-5 py-4 text-white">
        <div>
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="rounded-full border border-sky-400/30 bg-[#0E5A8A] px-2.5 py-0.5 text-[10px] font-extrabold tracking-wide uppercase">
              {{ layerMeta?.nama || active.layerSlug.replace(/-/g, ' ') }}
            </span>
            <span class="rounded-full border border-white/15 bg-white/10 px-2 py-0.5 text-[10px] font-bold text-[#F3D78D]">
              {{ geometryTypeLabel(active.feature.geometry?.type) }}
            </span>
          </div>
          <h3 class="mt-1.5 text-base font-extrabold">
            {{ String(props.nama || 'Detail Fitur Peta') }}
          </h3>
        </div>
        <button
          type="button"
          class="rounded-lg p-1 text-slate-300 hover:bg-white/10 hover:text-white"
          @click="close"
        >
          <X class="h-5 w-5" />
        </button>
      </div>

      <div class="flex-1 space-y-4 overflow-y-auto bg-[#F8FAFC] p-5 text-xs">
        <ProtectedImage
          v-if="mediaEndpoint"
          :endpoint="mediaEndpoint"
          :alt="String(props.nama || '')"
          class-name="h-44 w-full rounded-xl border border-slate-200"
        />

        <div class="flex flex-wrap gap-2">
          <span
            v-if="props.kedalaman_cm !== undefined && props.kedalaman_cm !== null"
            class="inline-flex items-center gap-1.5 rounded-lg border border-red-200 bg-red-50 px-3 py-1.5 font-extrabold text-red-800"
          >
            <Droplets class="h-3.5 w-3.5" />
            Identifikasi Kedalaman: {{ props.kedalaman_cm }} cm
          </span>

          <span
            v-if="props.level_bahaya || props.tingkat_abrasi"
            class="inline-flex items-center gap-1.5 rounded-lg border border-amber-200 bg-amber-50 px-3 py-1.5 font-extrabold text-amber-800"
          >
            <ShieldAlert class="h-3.5 w-3.5" />
            Level: {{ String(props.level_bahaya || props.tingkat_abrasi) }}
          </span>

          <span
            v-if="props.status"
            class="inline-flex items-center gap-1.5 rounded-lg border border-sky-200 bg-sky-50 px-3 py-1.5 font-bold text-sky-800"
          >
            <Info class="h-3.5 w-3.5" />
            Status: {{ String(props.status) }}
          </span>

          <span
            v-if="props.recorded_at"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-slate-50 px-3 py-1.5 font-semibold text-slate-700"
          >
            <Calendar class="h-3.5 w-3.5" />
            Tanggal Pantau: {{ String(props.recorded_at) }}
          </span>
        </div>

        <div
          v-if="active.feature.geometry?.type === 'Point'"
          class="font-mono-tabular flex items-center gap-1.5 rounded-xl border border-[#DCE4EE] bg-white px-3 py-2 text-[11px] text-slate-700"
        >
          <Compass class="h-3.5 w-3.5 text-[#0E5A8A]" />
          <span>
            Koordinat:
            {{ Number((active.feature.geometry.coordinates as number[])[1]).toFixed(6) }}° LU,
            {{ Number((active.feature.geometry.coordinates as number[])[0]).toFixed(6) }}° BT
          </span>
        </div>

        <div
          v-else-if="geometryMeasurement"
          class="font-mono-tabular flex items-center gap-1.5 rounded-xl border border-[#DCE4EE] bg-white px-3 py-2 text-[11px] font-bold text-[#0B1F3A]"
        >
          <Ruler class="h-3.5 w-3.5 text-[#0E5A8A]" />
          <span>{{ geometryMeasurement }}</span>
        </div>

        <div v-if="customAttributes.length > 0" class="grid grid-cols-2 gap-2">
          <div
            v-for="item in customAttributes"
            :key="item.key"
            class="rounded-xl border border-[#DCE4EE] bg-white p-3"
          >
            <div class="text-[10px] font-bold text-slate-500 uppercase">{{ item.label }}</div>
            <div class="tabular-nums mt-0.5 text-sm font-extrabold text-[#0B1F3A]">{{ item.value }}</div>
          </div>
        </div>

        <div v-if="parameters.length > 0" class="grid grid-cols-2 gap-2">
          <div
            v-for="(p, idx) in parameters"
            :key="idx"
            class="rounded-xl border border-[#DCE4EE] bg-white p-3"
          >
            <div class="text-[10px] font-bold text-slate-500 uppercase">{{ p.label }}</div>
            <div class="tabular-nums mt-0.5 text-sm font-extrabold text-[#0B1F3A]">{{ p.nilai }}</div>
          </div>
        </div>

        <div class="rounded-xl border border-[#DCE4EE] bg-white p-3.5 space-y-1">
          <div class="font-extrabold text-[#0B1F3A]">Uraian Pengamatan</div>
          <p class="leading-relaxed text-slate-600">
            {{ String(props.deskripsi || 'Tidak ada uraian tambahan.') }}
          </p>
        </div>

        <div
          v-if="props.rekomendasi"
          class="rounded-xl border border-emerald-200 bg-emerald-50/70 p-3"
        >
          <div class="font-extrabold text-emerald-900">Rekomendasi Tindakan</div>
          <p class="mt-1 leading-relaxed text-emerald-800">
            {{ String(props.rekomendasi) }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>
