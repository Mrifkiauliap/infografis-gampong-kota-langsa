<script setup lang="ts">
import { Calendar, Compass, Droplets, Info, ShieldAlert, X } from 'lucide-vue-next'
import { computed } from 'vue'
import ProtectedImage from '@/components/ProtectedImage.vue'
import { useDashboardStore } from '@/stores/dashboard'

const store = useDashboardStore()

const active = computed(() => store.selectedFeature)
const props = computed(() => active.value?.feature.properties || {})
const parameters = computed(() => {
  const raw = props.value.parameter
  return Array.isArray(raw) ? (raw as Array<{ label: string; nilai: string }>) : []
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
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4 backdrop-blur-xs"
  >
    <div
      class="flex max-h-[88vh] w-full max-w-xl flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl"
    >
      <div class="flex items-start justify-between border-b border-slate-200 bg-slate-900 px-5 py-4 text-white">
        <div>
          <span class="rounded-full bg-sky-600 px-2.5 py-0.5 text-[10px] font-extrabold uppercase">
            {{ active.layerSlug.replace(/-/g, ' ') }}
          </span>
          <h3 class="mt-1.5 text-base font-extrabold">
            {{ String(props.nama || 'Detail Fitur Peta') }}
          </h3>
        </div>
        <button
          type="button"
          class="rounded-lg p-1 text-slate-300 hover:bg-slate-800 hover:text-white"
          @click="close"
        >
          <X class="h-5 w-5" />
        </button>
      </div>

      <div class="flex-1 space-y-4 overflow-y-auto p-5 text-xs">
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
          class="flex items-center gap-1.5 rounded-lg bg-slate-100 px-3 py-2 font-mono text-[11px] text-slate-700"
        >
          <Compass class="h-3.5 w-3.5 text-sky-600" />
          <span>
            Koordinat:
            {{ Number((active.feature.geometry.coordinates as number[])[1]).toFixed(6) }}° LU,
            {{ Number((active.feature.geometry.coordinates as number[])[0]).toFixed(6) }}° BT
          </span>
        </div>

        <div v-if="parameters.length > 0" class="grid grid-cols-2 gap-2">
          <div
            v-for="(p, idx) in parameters"
            :key="idx"
            class="rounded-xl border border-slate-200 bg-slate-50 p-3"
          >
            <div class="text-[10px] font-bold text-slate-500 uppercase">{{ p.label }}</div>
            <div class="mt-0.5 text-sm font-extrabold text-slate-900">{{ p.nilai }}</div>
          </div>
        </div>

        <div class="space-y-1">
          <div class="font-extrabold text-slate-800">Uraian Pengamatan</div>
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
