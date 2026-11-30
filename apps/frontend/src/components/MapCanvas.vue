<script setup lang="ts">
import L from 'leaflet'
import {
  Box,
  Compass,
  Globe,
  Minus,
  Plus,
  SquareDashedMousePointer,
  X,
} from 'lucide-vue-next'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore, type BasemapId } from '@/stores/dashboard'
import type { GeoJSONFeature } from '@/types/api'

const props = defineProps<{
  readOnly?: boolean
}>()

const emit = defineEmits<{
  (e: 'cursor-move', coords: { lat: number; lng: number }): void
  (e: 'zoom-change', zoom: number): void
}>()

const auth = useAuthStore()
const store = useDashboardStore()

const mapEl = ref<HTMLElement | null>(null)
let map: L.Map | null = null
let basemapLayer: L.TileLayer | null = null
let boundaryGroup: L.LayerGroup | null = null
let thematicGroup: L.LayerGroup | null = null
let evacuationGroup: L.LayerGroup | null = null
let draftRectLayer: L.Rectangle | null = null
let drawStartLatLng: L.LatLng | null = null

const pendingBox = ref<{
  bounds: [[number, number], [number, number]]
  nama: string
  gampongId: number | null
  tingkatAbrasi: string
  kedalamanCm: number | null
  periodeBulan: string
  deskripsi: string
} | null>(null)
const savingBox = ref(false)
const boxError = ref('')

const canDrawAbrasion = computed(() => !props.readOnly && auth.hasPermission('features:write'))

function getTileLayer(id: BasemapId): L.TileLayer {
  switch (id) {
    case 'google_sat':
      return L.tileLayer('https://mt1.google.com/vt/lyrs=s&x={x}&y={y}&z={z}', {
        maxZoom: 20,
        attribution: '© Google Satellite',
      })
    case 'esri_sat':
      return L.tileLayer(
        'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
        { maxZoom: 19, attribution: '© Esri' },
      )
    case 'osm':
      return L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
        maxZoom: 19,
        attribution: '© OpenStreetMap',
      })
    case 'topo':
      return L.tileLayer('https://{s}.tile.opentopomap.org/{z}/{x}/{y}.png', {
        maxZoom: 17,
        attribution: '© OpenTopoMap',
      })
    default:
      return L.tileLayer('https://mt1.google.com/vt/lyrs=y&x={x}&y={y}&z={z}', {
        maxZoom: 20,
        attribution: '© Google Hybrid',
      })
  }
}

function renderBasemap() {
  if (!map) return
  if (basemapLayer) {
    map.removeLayer(basemapLayer)
  }
  basemapLayer = getTileLayer(store.basemap)
  basemapLayer.addTo(map)
}

function renderBoundaries() {
  if (!map || !boundaryGroup) return
  boundaryGroup.clearLayers()
  const fc = store.boundaries
  if (!fc) return

  let selectedLayer: L.GeoJSON | null = null

  for (const feat of fc.features) {
    const slug = String(feat.properties.slug || '')
    const nama = String(feat.properties.nama || 'Gampong')
    const kec = String(feat.properties.kecamatan_nama || '')
    const isHub = Boolean(feat.properties.is_evacuation_hub)
    const isActive = slug === store.activeSlug

    const geoLayer = L.geoJSON(feat as unknown as GeoJSON.GeoJsonObject, {
      style: {
        color: isActive ? '#f59e0b' : isHub ? '#0d9488' : '#94a3b8',
        weight: isActive ? 4 : 1.5,
        dashArray: isActive ? undefined : '4,4',
        fillColor: isActive ? '#0ea5e9' : isHub ? '#14b8a6' : '#64748b',
        fillOpacity: isActive ? Math.max(0.38, store.opacity * 0.65) : 0.1,
      },
    })

    const tooltipHtml = isHub
      ? `<div class="text-xs font-bold">${nama}</div><div class="text-[10px] text-teal-700 font-bold">★ Titik Kumpul Evakuasi · Kec. ${kec}</div>`
      : `<div class="text-xs font-bold">${nama}</div><div class="text-[10px] text-slate-600">Kec. ${kec}</div>`

    geoLayer.bindTooltip(tooltipHtml, { sticky: true })
    geoLayer.on('click', () => {
      if (slug) {
        void store.selectGampong(slug, store.selectedYear, store.selectedMonth)
      }
    })
    geoLayer.addTo(boundaryGroup)
    if (isActive) {
      selectedLayer = geoLayer
    }
  }

  if (selectedLayer) {
    selectedLayer.bringToFront()
  }
}

function buildMarkerIcon(colorHex: string, kedalaman: unknown, isHub: boolean) {
  const depthBadge =
    kedalaman !== undefined && kedalaman !== null && String(kedalaman) !== ''
      ? `<span class="absolute -top-2 -right-3 rounded-full bg-slate-900 px-1.5 py-0.5 text-[9px] font-extrabold text-amber-300 shadow ring-1 ring-white">${kedalaman}cm</span>`
      : ''

  const ringColor = isHub ? '#0d9488' : colorHex
  return L.divIcon({
    className: 'custom-map-pin',
    html: `<div class="relative flex h-7 w-7 items-center justify-center">
      <span class="marker-pulse-ring absolute inset-0 rounded-full" style="background-color:${ringColor}; opacity:0.35"></span>
      <span class="relative flex h-5 w-5 items-center justify-center rounded-full border-2 border-white shadow-md" style="background-color:${ringColor}">
        <span class="h-1.5 w-1.5 rounded-full bg-white"></span>
      </span>
      ${depthBadge}
    </div>`,
    iconSize: [28, 28],
    iconAnchor: [14, 14],
  })
}

function renderThematicLayers() {
  if (!map || !thematicGroup) return
  thematicGroup.clearLayers()

  for (const layerMeta of store.allLayers) {
    if (!store.visibleLayerSlugs.has(layerMeta.slug)) continue
    const fc = store.layerFeatures[layerMeta.slug]
    if (!fc) continue

    for (const feat of fc.features) {
      const gtype = feat.geometry?.type
      const props = feat.properties || {}
      const nama = String(props.nama || layerMeta.nama)
      const isHub = Boolean(props.is_evacuation_hub) || layerMeta.slug === 'titik-kumpul-evakuasi'

      if (gtype === 'Point') {
        const coords = feat.geometry.coordinates as [number, number]
        if (!Array.isArray(coords) || coords.length < 2) continue
        const marker = L.marker([coords[1], coords[0]], {
          icon: buildMarkerIcon(layerMeta.color_hex, props.kedalaman_cm, isHub),
        })
        const depthText =
          props.kedalaman_cm !== undefined && props.kedalaman_cm !== null
            ? `<div class="text-[11px] font-bold text-red-700">Kedalaman: ${props.kedalaman_cm} cm</div>`
            : ''
        marker.bindTooltip(`<div class="text-xs font-bold">${nama}</div>${depthText}`)
        marker.on('click', () => {
          store.selectedFeature = { layerSlug: layerMeta.slug, feature: feat as GeoJSONFeature }
        })
        marker.addTo(thematicGroup)
      } else {
        const isRect = props.draw_mode === 'rectangle' || layerMeta.slug === 'risiko-abrasi'
        const polyLayer = L.geoJSON(feat as unknown as GeoJSON.GeoJsonObject, {
          style: {
            color: layerMeta.color_hex,
            weight: gtype === 'LineString' ? 2.2 : isRect ? 2.5 : 1.5,
            dashArray: isRect ? '6,4' : undefined,
            fillColor: layerMeta.color_hex,
            fillOpacity: gtype === 'LineString' ? 0 : Math.max(0.18, store.opacity * 0.55),
            opacity: Math.max(0.35, store.opacity),
          },
        })
        const infoText = props.tingkat_abrasi
          ? `Tingkat Abrasi: ${props.tingkat_abrasi}`
          : String(props.deskripsi || layerMeta.nama)
        polyLayer.bindTooltip(`<div class="text-xs font-bold">${nama}</div><div class="text-[10px] text-slate-600">${infoText}</div>`, {
          sticky: true,
        })
        polyLayer.on('click', () => {
          store.selectedFeature = { layerSlug: layerMeta.slug, feature: feat as GeoJSONFeature }
        })
        polyLayer.addTo(thematicGroup)
      }
    }
  }
}

function renderEvacuationRoutes() {
  if (!map || !evacuationGroup) return
  evacuationGroup.clearLayers()
  if (!store.visibleLayerSlugs.has('titik-kumpul-evakuasi')) return

  for (const snap of store.snapshots) {
    if (snap.route_geojson) {
      L.geoJSON(
        {
          type: 'Feature',
          properties: {},
          geometry: snap.route_geojson,
        } as unknown as GeoJSON.GeoJsonObject,
        {
          style: {
            color: '#0d9488',
            weight: 3.5,
            dashArray: '8,6',
            opacity: 0.9,
          },
        },
      )
        .bindTooltip(
          `<div class="text-xs font-bold">Rute Snapshot: ${snap.nama_lokasi}</div><div class="text-[10px] text-teal-700">Tujuan: ${snap.tujuan_nama}</div>`,
          { sticky: true },
        )
        .addTo(evacuationGroup)
    }
  }
}

function flyToActiveVillage() {
  if (!map || !store.activeGampong?.center) return
  map.flyTo([store.activeGampong.center.lat, store.activeGampong.center.lng], 15, {
    duration: 0.9,
  })
}

function resetToKotaLangsa() {
  if (!map) return
  map.flyTo([4.474, 97.968], 13, { duration: 0.8 })
}

function updateDrawMode(enabled: boolean) {
  if (!map) return
  if (enabled) {
    map.dragging.disable()
    map.getContainer().style.cursor = 'crosshair'
  } else {
    map.dragging.enable()
    map.getContainer().style.cursor = ''
    if (draftRectLayer) {
      map.removeLayer(draftRectLayer)
      draftRectLayer = null
    }
    drawStartLatLng = null
  }
}

async function saveAbrasionBox() {
  if (!pendingBox.value) return
  const layerMeta = store.allLayers.find((l) => l.slug === 'risiko-abrasi')
  if (!layerMeta) {
    boxError.value = 'Layer risiko-abrasi tidak ditemukan di sistem'
    return
  }
  if (!pendingBox.value.nama.trim()) {
    boxError.value = 'Nama area abrasi wajib diisi'
    return
  }

  savingBox.value = true
  boxError.value = ''
  try {
    const [[south, west], [north, east]] = pendingBox.value.bounds
    await api.createFeature({
      layer_id: layerMeta.id,
      gampong_id: pendingBox.value.gampongId,
      nama: pendingBox.value.nama.trim(),
      deskripsi: pendingBox.value.deskripsi.trim(),
      geometry: {
        type: 'Polygon',
        coordinates: [
          [
            [west, south],
            [east, south],
            [east, north],
            [west, north],
            [west, south],
          ],
        ],
      },
      properties: {
        draw_mode: 'rectangle',
        domain: 'kebencanaan',
        tingkat_abrasi: pendingBox.value.tingkatAbrasi,
        kedalaman_cm: pendingBox.value.kedalamanCm,
        periode_bulan: pendingBox.value.periodeBulan,
      },
      recorded_at: `${pendingBox.value.periodeBulan}-01`,
    })
    await store.reloadLayer('risiko-abrasi')
    if (!store.visibleLayerSlugs.has('risiko-abrasi')) {
      await store.toggleLayer('risiko-abrasi', true)
    }
    pendingBox.value = null
    store.isDrawAbrasionMode = false
  } catch (err) {
    boxError.value = err instanceof Error ? err.message : 'Gagal menyimpan kotak abrasi'
  } finally {
    savingBox.value = false
  }
}

onMounted(() => {
  if (!mapEl.value) return
  map = L.map(mapEl.value, {
    center: [4.474, 97.968],
    zoom: 13,
    zoomControl: false,
  })

  boundaryGroup = L.layerGroup().addTo(map)
  thematicGroup = L.layerGroup().addTo(map)
  evacuationGroup = L.layerGroup().addTo(map)

  renderBasemap()
  renderBoundaries()
  renderThematicLayers()
  renderEvacuationRoutes()

  map.on('mousemove', (e: L.LeafletMouseEvent) => {
    emit('cursor-move', { lat: e.latlng.lat, lng: e.latlng.lng })
    if (store.isDrawAbrasionMode && drawStartLatLng && map) {
      const bounds = L.latLngBounds(drawStartLatLng, e.latlng)
      if (!draftRectLayer) {
        draftRectLayer = L.rectangle(bounds, {
          color: '#dc2626',
          weight: 2,
          dashArray: '5,5',
          fillOpacity: 0.25,
        }).addTo(map)
      } else {
        draftRectLayer.setBounds(bounds)
      }
    }
  })

  map.on('mousedown', (e: L.LeafletMouseEvent) => {
    if (!store.isDrawAbrasionMode) return
    drawStartLatLng = e.latlng
  })

  map.on('mouseup', (e: L.LeafletMouseEvent) => {
    if (!store.isDrawAbrasionMode || !drawStartLatLng || !map) return
    const bounds = L.latLngBounds(drawStartLatLng, e.latlng)
    drawStartLatLng = null
    if (draftRectLayer) {
      map.removeLayer(draftRectLayer)
      draftRectLayer = null
    }
    const sw = bounds.getSouthWest()
    const ne = bounds.getNorthEast()
    if (Math.abs(ne.lat - sw.lat) < 0.0001 || Math.abs(ne.lng - sw.lng) < 0.0001) {
      return
    }
    const monthStr = String(store.selectedMonth || 5).padStart(2, '0')
    pendingBox.value = {
      bounds: [
        [Number(sw.lat.toFixed(6)), Number(sw.lng.toFixed(6))],
        [Number(ne.lat.toFixed(6)), Number(ne.lng.toFixed(6))],
      ],
      nama: '',
      gampongId: store.activeGampong?.id ?? null,
      tingkatAbrasi: 'Tinggi',
      kedalamanCm: null,
      periodeBulan: `${store.selectedYear}-${monthStr}`,
      deskripsi: '',
    }
  })

  map.on('zoomend', () => {
    if (map) {
      emit('zoom-change', map.getZoom())
    }
  })
})

onBeforeUnmount(() => {
  if (map) {
    map.remove()
    map = null
  }
})

watch(() => store.basemap, renderBasemap)
watch(() => [store.boundaries, store.activeSlug, store.opacity], renderBoundaries, { deep: true })
watch(
  () => [store.visibleLayerSlugs, store.layerFeatures, store.opacity],
  () => {
    renderThematicLayers()
    renderEvacuationRoutes()
  },
  { deep: true },
)
watch(() => store.snapshots, renderEvacuationRoutes, { deep: true })
watch(() => store.activeGampong?.slug, flyToActiveVillage)
watch(() => store.isDrawAbrasionMode, updateDrawMode)
</script>

<template>
  <main class="map-wrapper-isolate relative flex-1 overflow-hidden bg-slate-200">
    <!-- Banner mode gambar kotak abrasi -->
    <div
      v-if="store.isDrawAbrasionMode"
      class="absolute top-3 left-1/2 z-20 flex -translate-x-1/2 items-center gap-2 rounded-full border border-red-300 bg-red-600 px-4 py-1.5 text-xs font-bold text-white shadow-lg"
    >
      <SquareDashedMousePointer class="h-4 w-4" />
      <span>Mode Kotak Abrasi Aktif — Seret persegi panjang di area yang mengalami abrasi</span>
      <button
        type="button"
        class="ml-1 rounded-full bg-white/20 p-0.5 hover:bg-white/30"
        @click="store.isDrawAbrasionMode = false"
      >
        <X class="h-3.5 w-3.5" />
      </button>
    </div>

    <!-- Viewport 2D/3D -->
    <div class="map-3d-viewport">
      <div :class="['map-3d-canvas', { 'is-3d': store.is3D }]">
        <div ref="mapEl" class="h-full w-full" />
      </div>
    </div>

    <!-- Kontrol Peta Kanan Atas -->
    <div class="absolute top-3 right-3 z-20 flex flex-col gap-2">
      <div class="flex flex-col overflow-hidden rounded-xl border border-slate-200 bg-white/95 shadow-md">
        <button
          type="button"
          title="Perbesar peta"
          class="border-b border-slate-200 p-2 text-slate-700 hover:bg-slate-100"
          @click="map?.zoomIn()"
        >
          <Plus class="h-4 w-4" />
        </button>
        <button
          type="button"
          title="Perkecil peta"
          class="border-b border-slate-200 p-2 text-slate-700 hover:bg-slate-100"
          @click="map?.zoomOut()"
        >
          <Minus class="h-4 w-4" />
        </button>
        <button
          type="button"
          title="Pusatkan ke gampong aktif"
          class="border-b border-slate-200 p-2 text-sky-700 hover:bg-sky-50"
          @click="flyToActiveVillage"
        >
          <Compass class="h-4 w-4" />
        </button>
        <button
          type="button"
          title="Lihat keseluruhan 5 gampong Kota Langsa"
          class="p-2 text-slate-700 hover:bg-slate-100"
          @click="resetToKotaLangsa"
        >
          <Globe class="h-4 w-4" />
        </button>
      </div>

      <button
        type="button"
        :class="[
          'flex items-center justify-center gap-1 rounded-xl border px-2.5 py-2 text-xs font-extrabold shadow-md transition',
          store.is3D
            ? 'border-sky-600 bg-sky-600 text-white'
            : 'border-slate-200 bg-white/95 text-slate-800 hover:bg-slate-100',
        ]"
        @click="store.is3D = !store.is3D"
      >
        <Box class="h-3.5 w-3.5" />
        <span>{{ store.is3D ? '3D Aktif' : 'Mode 3D' }}</span>
      </button>

      <button
        v-if="canDrawAbrasion"
        type="button"
        title="Gambar kotak daerah abrasi"
        :class="[
          'flex items-center justify-center rounded-xl border p-2 shadow-md transition',
          store.isDrawAbrasionMode
            ? 'border-red-600 bg-red-600 text-white'
            : 'border-slate-200 bg-white/95 text-red-700 hover:bg-red-50',
        ]"
        @click="store.isDrawAbrasionMode = !store.isDrawAbrasionMode"
      >
        <SquareDashedMousePointer class="h-4 w-4" />
      </button>
    </div>

    <!-- Form Simpan Kotak Abrasi setelah drag -->
    <div
      v-if="pendingBox"
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4"
    >
      <div class="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-5 shadow-2xl">
        <div class="flex items-center justify-between border-b border-slate-200 pb-3">
          <h3 class="text-sm font-extrabold text-slate-900">
            Simpan Kotak Area Abrasi
          </h3>
          <button
            type="button"
            class="rounded-lg p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
            @click="pendingBox = null"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <form class="mt-3 space-y-3 text-xs" @submit.prevent="saveAbrasionBox">
          <div class="rounded-lg bg-red-50 px-3 py-2 font-mono text-[10px] text-red-800">
            Batas Kotak: [{{ pendingBox.bounds[0][0] }}, {{ pendingBox.bounds[0][1] }}] → [{{
              pendingBox.bounds[1][0]
            }}, {{ pendingBox.bounds[1][1] }}]
          </div>

          <div>
            <label class="mb-1 block font-bold text-slate-700">Nama Lokasi Abrasi *</label>
            <input
              v-model="pendingBox.nama"
              type="text"
              required
              placeholder="Contoh: Area Abrasi Tepi Alur Sungai Pauh"
              class="w-full rounded-lg border border-slate-300 px-3 py-2 focus:border-sky-500 focus:outline-none"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="mb-1 block font-bold text-slate-700">Gampong Terkait</label>
              <select
                v-model="pendingBox.gampongId"
                class="w-full rounded-lg border border-slate-300 px-2.5 py-2 focus:border-sky-500 focus:outline-none"
              >
                <option :value="null">— Lintas Wilayah —</option>
                <option v-for="g in store.gampongs" :key="g.id" :value="g.id">
                  {{ g.nama }}
                </option>
              </select>
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-700">Tingkat Abrasi</label>
              <select
                v-model="pendingBox.tingkatAbrasi"
                class="w-full rounded-lg border border-slate-300 px-2.5 py-2 focus:border-sky-500 focus:outline-none"
              >
                <option value="Rendah">Rendah</option>
                <option value="Sedang">Sedang</option>
                <option value="Tinggi">Tinggi</option>
                <option value="Sangat Tinggi">Sangat Tinggi</option>
              </select>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="mb-1 block font-bold text-slate-700">Kedalaman Gerusan (cm)</label>
              <input
                v-model.number="pendingBox.kedalamanCm"
                type="number"
                step="0.5"
                min="0"
                placeholder="Opsional, mis. 110"
                class="w-full rounded-lg border border-slate-300 px-3 py-2 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-700">Periode Bulan</label>
              <input
                v-model="pendingBox.periodeBulan"
                type="month"
                class="w-full rounded-lg border border-slate-300 px-3 py-2 focus:border-sky-500 focus:outline-none"
              />
            </div>
          </div>

          <div>
            <label class="mb-1 block font-bold text-slate-700">Catatan Pengamatan</label>
            <textarea
              v-model="pendingBox.deskripsi"
              rows="2"
              placeholder="Uraian kondisi garis pantai atau tebing sungai..."
              class="w-full rounded-lg border border-slate-300 p-2.5 focus:border-sky-500 focus:outline-none"
            />
          </div>

          <div v-if="boxError" class="rounded-lg bg-red-50 px-3 py-2 font-semibold text-red-700">
            {{ boxError }}
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <button
              type="button"
              class="rounded-xl bg-slate-100 px-4 py-2 font-bold text-slate-700 hover:bg-slate-200"
              @click="pendingBox = null"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="savingBox"
              class="rounded-xl bg-red-600 px-4 py-2 font-bold text-white shadow hover:bg-red-700 disabled:opacity-50"
            >
              {{ savingBox ? 'Menyimpan...' : 'Simpan Kotak Abrasi' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </main>
</template>
