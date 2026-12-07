<script setup lang="ts">
import L from 'leaflet'
import { Box, Compass, Globe, Minus, Plus } from 'lucide-vue-next'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useDashboardStore, type BasemapId } from '@/stores/dashboard'
import type { GeoJSONFeature } from '@/types/api'

defineProps<{
  readOnly?: boolean
}>()

const emit = defineEmits<{
  (e: 'cursor-move', coords: { lat: number; lng: number }): void
  (e: 'zoom-change', zoom: number): void
}>()

const store = useDashboardStore()

const mapEl = ref<HTMLElement | null>(null)
let map: L.Map | null = null
let basemapLayer: L.TileLayer | null = null
let boundaryGroup: L.LayerGroup | null = null
let thematicGroup: L.LayerGroup | null = null
let evacuationGroup: L.LayerGroup | null = null
let resizeObserver: ResizeObserver | null = null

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
            weight: gtype === 'LineString' || gtype === 'MultiLineString' ? 3.5 : isRect ? 2.5 : 2,
            dashArray: isRect ? '6,4' : undefined,
            fillColor: layerMeta.color_hex,
            fillOpacity:
              gtype === 'LineString' || gtype === 'MultiLineString'
                ? 0
                : Math.max(0.18, store.opacity * 0.55),
            opacity: Math.max(0.45, store.opacity),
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
  })

  map.on('zoomend', () => {
    if (map) {
      emit('zoom-change', map.getZoom())
    }
  })

  resizeObserver = new ResizeObserver(() => {
    map?.invalidateSize()
  })
  resizeObserver.observe(mapEl.value)
  requestAnimationFrame(() => {
    map?.invalidateSize()
  })
})

onBeforeUnmount(() => {
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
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
</script>

<template>
  <main class="map-wrapper-isolate relative min-h-[420px] flex-1 overflow-hidden bg-[#E6ECF3]">
    <!-- Status Wilayah Aktif (Kiri Atas) -->
    <div
      v-if="store.activeGampong"
      class="pointer-events-none absolute top-3 left-3 z-20 hidden max-w-xs items-center gap-2.5 rounded-xl border border-[#DCE4EE] bg-white/92 px-3 py-2 shadow-sm backdrop-blur-md sm:flex"
    >
      <span class="h-2.5 w-2.5 shrink-0 rounded-full bg-[#0E5A8A] ring-2 ring-sky-100" />
      <div class="min-w-0 leading-tight">
        <div class="truncate text-xs font-extrabold text-[#0B1F3A]">
          {{ store.activeGampong.nama }}
        </div>
        <div class="truncate text-[10px] font-medium text-slate-500">
          Kec. {{ store.activeGampong.kecamatan.nama }} ·
          <span class="font-mono-tabular font-semibold text-[#0E5A8A]">
            {{ store.visibleLayerSlugs.size }}
          </span>
          lapisan aktif
        </div>
      </div>
    </div>

    <!-- Viewport 2D/3D -->
    <div class="map-3d-viewport">
      <div :class="['map-3d-canvas', { 'is-3d': store.is3D }]">
        <div ref="mapEl" class="h-full w-full" />
      </div>
    </div>

    <!-- Kontrol Peta Kanan Atas -->
    <div class="absolute top-3 right-3 z-20 flex flex-col items-end gap-2">
      <div class="flex flex-col overflow-hidden rounded-xl border border-[#DCE4EE] bg-white/95 shadow-sm backdrop-blur-md">
        <button
          type="button"
          title="Perbesar peta"
          class="flex h-9 w-9 items-center justify-center border-b border-[#DCE4EE] text-[#0B1F3A] transition hover:bg-[#F4F7FA]"
          @click="map?.zoomIn()"
        >
          <Plus class="h-4 w-4" />
        </button>
        <button
          type="button"
          title="Perkecil peta"
          class="flex h-9 w-9 items-center justify-center border-b border-[#DCE4EE] text-[#0B1F3A] transition hover:bg-[#F4F7FA]"
          @click="map?.zoomOut()"
        >
          <Minus class="h-4 w-4" />
        </button>
        <button
          type="button"
          title="Pusatkan ke gampong aktif"
          class="flex h-9 w-9 items-center justify-center border-b border-[#DCE4EE] text-[#0E5A8A] transition hover:bg-[#F0F7FC]"
          @click="flyToActiveVillage"
        >
          <Compass class="h-4 w-4" />
        </button>
        <button
          type="button"
          title="Lihat keseluruhan 5 gampong Kota Langsa"
          class="flex h-9 w-9 items-center justify-center text-slate-700 transition hover:bg-[#F4F7FA]"
          @click="resetToKotaLangsa"
        >
          <Globe class="h-4 w-4" />
        </button>
      </div>

      <button
        type="button"
        :class="[
          'flex items-center justify-center gap-1.5 rounded-xl border px-3 py-2 text-xs font-extrabold shadow-sm backdrop-blur-md transition',
          store.is3D
            ? 'border-[#0B1F3A] bg-[#0B1F3A] text-white'
            : 'border-[#DCE4EE] bg-white/95 text-[#0B1F3A] hover:bg-[#F4F7FA]',
        ]"
        @click="store.is3D = !store.is3D"
      >
        <Box class="h-3.5 w-3.5" />
        <span>{{ store.is3D ? '3D Aktif' : 'Mode 3D' }}</span>
      </button>
    </div>
  </main>
</template>
