<script setup lang="ts">
import L from 'leaflet'
import {
  Hand,
  Keyboard,
  LocateFixed,
  Maximize2,
  Minimize2,
  Minus,
  MousePointerClick,
  Plus,
  Redo2,
  Trash2,
  Undo2,
  X,
} from 'lucide-vue-next'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useDashboardStore, type BasemapId } from '@/stores/dashboard'
import type { AdminFeatureRecord, GeoJSONGeometry } from '@/types/api'
import {
  calculatePolygonAreaSqMeters,
  calculatePolylineLengthMeters,
  formatArea,
  formatDistance,
} from '@/utils/spatial'

type VertexList = Array<[number, number]>
const MAX_HISTORY = 50

const props = withDefaults(
  defineProps<{
    mode: 'point' | 'polygon' | 'line'
    modelValue: GeoJSONGeometry | null
    accentColor?: string
    existingFeatures?: AdminFeatureRecord[]
    selectedFeatureId?: number | null
    heightClass?: string
  }>(),
  {
    accentColor: '#0284c7',
    existingFeatures: () => [],
    selectedFeatureId: null,
    heightClass: 'h-[460px]',
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: GeoJSONGeometry | null): void
  (e: 'select-feature', feature: AdminFeatureRecord): void
  (e: 'point-change', coords: { lat: number; lng: number } | null): void
}>()

const store = useDashboardStore()
const mapEl = ref<HTMLElement | null>(null)
const localBasemap = ref<BasemapId>(store.basemap)
const vertices = ref<VertexList>([]) // [lng, lat]
const historyPast = ref<VertexList[]>([])
const historyFuture = ref<VertexList[]>([])
const isFullscreen = ref(false)
const showShortcuts = ref(false)
const interactionMode = ref<'draw' | 'pan'>('draw')
let suppressPropSync = false

let map: L.Map | null = null
let tileLayer: L.TileLayer | null = null
let boundaryGroup: L.LayerGroup | null = null
let existingGroup: L.LayerGroup | null = null
let drawGroup: L.LayerGroup | null = null
let previewGroup: L.LayerGroup | null = null
let activeShapeLayer: L.Polyline | L.Polygon | null = null
let resizeObserver: ResizeObserver | null = null

const basemapOptions: Array<{ id: BasemapId; label: string }> = [
  { id: 'google_hybrid', label: 'Google Hibrida' },
  { id: 'google_sat', label: 'Google Satelit' },
  { id: 'esri_sat', label: 'Esri Satelit' },
  { id: 'osm', label: 'OpenStreetMap' },
  { id: 'topo', label: 'Topografi' },
]

const shortcutList = [
  { keys: 'Ctrl + Z', label: 'Urungkan langkah (Undo)' },
  { keys: 'Ctrl + Y', label: 'Ulangi langkah (Redo)' },
  { keys: 'Backspace', label: 'Undo titik terakhir' },
  { keys: 'Seret Titik +', label: 'Sisip & geser tengah garis/sisi' },
  { keys: 'Klik Kanan Titik', label: 'Hapus titik sudut tertentu' },
  { keys: 'M', label: 'Pindah mode Tambah Titik / Geser & Edit' },
  { keys: 'F / Esc', label: 'Masuk / Keluar layar penuh' },
  { keys: 'C', label: 'Fokus kamera ke gambar' },
  { keys: 'R', label: 'Reset tampilan Kota Langsa' },
  { keys: '+ / -', label: 'Perbesar / Perkecil peta' },
]

function cloneVertices(list: VertexList): VertexList {
  return list.map(([lng, lat]) => [lng, lat])
}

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

const liveMeasureText = computed(() => {
  if (props.mode === 'point') {
    const pt = vertices.value[0]
    return pt ? `${pt[1].toFixed(6)}° LU, ${pt[0].toFixed(6)}° BT` : 'Belum ada titik'
  }
  if (props.mode === 'line') {
    if (vertices.value.length < 2) return `${vertices.value.length} titik (minimal 2)`
    return `${vertices.value.length} titik · Panjang ${formatDistance(
      calculatePolylineLengthMeters(vertices.value),
    )}`
  }
  if (vertices.value.length < 3) return `${vertices.value.length} titik sudut (minimal 3)`
  return `${vertices.value.length} sudut · Estimasi Luas ${formatArea(
    calculatePolygonAreaSqMeters(vertices.value),
  )}`
})

function extractVerticesFromGeometry(geom: GeoJSONGeometry | null): VertexList {
  if (!geom) return []
  if (geom.type === 'Point' && Array.isArray(geom.coordinates)) {
    const lng = Number(geom.coordinates[0])
    const lat = Number(geom.coordinates[1])
    if (Number.isFinite(lng) && Number.isFinite(lat)) return [[lng, lat]]
    return []
  }
  if (geom.type === 'LineString' && Array.isArray(geom.coordinates)) {
    return (geom.coordinates as unknown[])
      .filter((c): c is [number, number] => Array.isArray(c) && c.length >= 2)
      .map((c) => [Number(c[0]), Number(c[1])])
  }
  if (geom.type === 'Polygon' && Array.isArray(geom.coordinates)) {
    const outer = (geom.coordinates as unknown[])[0]
    if (!Array.isArray(outer)) return []
    const pts = outer
      .filter((c): c is [number, number] => Array.isArray(c) && c.length >= 2)
      .map((c): [number, number] => [Number(c[0]), Number(c[1])])
    const first = pts[0]
    const last = pts[pts.length - 1]
    if (pts.length > 1 && first && last && first[0] === last[0] && first[1] === last[1]) {
      pts.pop()
    }
    return pts
  }
  return []
}

function buildGeometryFromVertices(pts: VertexList): GeoJSONGeometry | null {
  if (props.mode === 'point') {
    const p = pts[0]
    return p ? { type: 'Point', coordinates: [p[0], p[1]] } : null
  }
  if (props.mode === 'line') {
    if (pts.length < 2) return null
    return { type: 'LineString', coordinates: pts.map((p) => [p[0], p[1]]) }
  }
  if (pts.length < 3) return null
  const first = pts[0]
  if (!first) return null
  const closed = [...pts.map((p) => [p[0], p[1]]), [first[0], first[1]]]
  return { type: 'Polygon', coordinates: [closed] }
}

function emitCurrentVertices() {
  suppressPropSync = true
  const geom = buildGeometryFromVertices(vertices.value)
  emit('update:modelValue', geom)
  if (props.mode === 'point') {
    const p = vertices.value[0]
    emit('point-change', p ? { lat: p[1], lng: p[0] } : null)
  }
  queueMicrotask(() => {
    suppressPropSync = false
  })
}

function commitVertices(next: VertexList) {
  historyPast.value = [
    ...historyPast.value.slice(-(MAX_HISTORY - 1)),
    cloneVertices(vertices.value),
  ]
  historyFuture.value = []
  vertices.value = cloneVertices(next)
  renderDrawingOverlay()
  emitCurrentVertices()
}

function undoAction() {
  if (historyPast.value.length === 0) return
  const prev = historyPast.value[historyPast.value.length - 1]
  if (!prev) return
  historyPast.value = historyPast.value.slice(0, -1)
  historyFuture.value = [...historyFuture.value, cloneVertices(vertices.value)]
  vertices.value = cloneVertices(prev)
  renderDrawingOverlay()
  emitCurrentVertices()
}

function redoAction() {
  if (historyFuture.value.length === 0) return
  const next = historyFuture.value[historyFuture.value.length - 1]
  if (!next) return
  historyFuture.value = historyFuture.value.slice(0, -1)
  historyPast.value = [...historyPast.value, cloneVertices(vertices.value)]
  vertices.value = cloneVertices(next)
  renderDrawingOverlay()
  emitCurrentVertices()
}

function renderBasemap() {
  if (!map) return
  if (tileLayer) map.removeLayer(tileLayer)
  tileLayer = getTileLayer(localBasemap.value)
  tileLayer.addTo(map)
}

function renderBoundaries() {
  if (!map || !boundaryGroup) return
  boundaryGroup.clearLayers()
  const fc = store.boundaries
  if (!fc) return

  for (const feat of fc.features) {
    const nama = String(feat.properties.nama || 'Gampong')
    const kec = String(feat.properties.kecamatan_nama || '')
    L.geoJSON(feat as unknown as GeoJSON.GeoJsonObject, {
      interactive: false,
      style: {
        color: '#64748b',
        weight: 1.5,
        dashArray: '4,4',
        fillColor: '#94a3b8',
        fillOpacity: 0.06,
      },
    })
      .bindTooltip(`${nama} · Kec. ${kec}`, { sticky: false })
      .addTo(boundaryGroup)
  }
}

function renderExistingFeatures() {
  if (!map || !existingGroup) return
  existingGroup.clearLayers()

  for (const feat of props.existingFeatures) {
    const gtype = feat.geometry?.type
    const isSelected = props.selectedFeatureId === feat.id
    const color = isSelected ? '#f59e0b' : props.accentColor

    if (gtype === 'Point' && Array.isArray(feat.geometry.coordinates)) {
      const lng = Number(feat.geometry.coordinates[0])
      const lat = Number(feat.geometry.coordinates[1])
      if (!Number.isFinite(lat) || !Number.isFinite(lng)) continue
      const marker = L.circleMarker([lat, lng], {
        radius: isSelected ? 9 : 6,
        color: '#ffffff',
        weight: 2,
        fillColor: color,
        fillOpacity: isSelected ? 0.95 : 0.65,
      })
      marker.bindTooltip(`${feat.nama} (klik untuk edit)`)
      marker.on('click', (ev: L.LeafletMouseEvent) => {
        L.DomEvent.stopPropagation(ev)
        emit('select-feature', feat)
      })
      marker.addTo(existingGroup)
    } else if (feat.geometry) {
      const layer = L.geoJSON(
        { type: 'Feature', properties: {}, geometry: feat.geometry } as unknown as GeoJSON.GeoJsonObject,
        {
          style: {
            color,
            weight: isSelected ? 4 : 2.5,
            opacity: isSelected ? 0.95 : 0.55,
            fillColor: color,
            fillOpacity: gtype === 'LineString' ? 0 : isSelected ? 0.35 : 0.14,
          },
        },
      )
      layer.bindTooltip(`${feat.nama} (klik untuk edit)`, { sticky: true })
      layer.on('click', (ev: L.LeafletMouseEvent) => {
        L.DomEvent.stopPropagation(ev)
        emit('select-feature', feat)
      })
      layer.addTo(existingGroup)
    }
  }
}

function clearPreview() {
  previewGroup?.clearLayers()
}

function renderCursorPreview(cursor?: L.LatLng) {
  if (!previewGroup) return
  previewGroup.clearLayers()
  if (
    !cursor ||
    interactionMode.value !== 'draw' ||
    props.mode === 'point' ||
    vertices.value.length === 0
  ) {
    return
  }
  const last = vertices.value[vertices.value.length - 1]
  if (!last) return
  L.polyline(
    [
      [last[1], last[0]],
      [cursor.lat, cursor.lng],
    ],
    {
      interactive: false,
      color: props.accentColor,
      weight: 2,
      dashArray: '5,5',
      opacity: 0.75,
    },
  ).addTo(previewGroup)

  if (props.mode === 'polygon' && vertices.value.length >= 2) {
    const first = vertices.value[0]
    if (first) {
      L.polyline(
        [
          [cursor.lat, cursor.lng],
          [first[1], first[0]],
        ],
        {
          interactive: false,
          color: props.accentColor,
          weight: 1.5,
          dashArray: '4,6',
          opacity: 0.45,
        },
      ).addTo(previewGroup)
    }
  }
}

function renderDrawingOverlay() {
  if (!map || !drawGroup) return
  drawGroup.clearLayers()
  activeShapeLayer = null
  clearPreview()

  const latLngs: L.LatLngExpression[] = vertices.value.map(([lng, lat]) => [lat, lng])

  if (props.mode === 'point') {
    const pt = vertices.value[0]
    if (pt) {
      const marker = L.marker([pt[1], pt[0]], {
        draggable: true,
        icon: L.divIcon({
          className: 'spatial-draw-pin',
          html: `<div class="flex h-7 w-7 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border-2 border-white shadow-lg" style="background-color:${props.accentColor}">
            <span class="h-2 w-2 rounded-full bg-white"></span>
          </div>`,
          iconSize: [0, 0],
        }),
      })
      marker.on('dragend', () => {
        const ll = marker.getLatLng()
        commitVertices([[Number(ll.lng.toFixed(6)), Number(ll.lat.toFixed(6))]])
      })
      marker.addTo(drawGroup)
    }
    return
  }

  if (props.mode === 'line' && latLngs.length >= 2) {
    activeShapeLayer = L.polyline(latLngs, {
      color: props.accentColor,
      weight: 4,
      opacity: 0.95,
    }).addTo(drawGroup)
  } else if (props.mode === 'polygon') {
    if (latLngs.length === 2) {
      activeShapeLayer = L.polyline(latLngs, {
        color: props.accentColor,
        weight: 2.5,
        dashArray: '5,5',
      }).addTo(drawGroup)
    } else if (latLngs.length >= 3) {
      activeShapeLayer = L.polygon(latLngs, {
        color: props.accentColor,
        weight: 2.5,
        fillColor: props.accentColor,
        fillOpacity: 0.28,
      }).addTo(drawGroup)
    }
  }

  // Titik bantu tengah (ghost handle "+") untuk sisip & langsung geser sisi garis/poligon
  const segCount =
    props.mode === 'polygon' && vertices.value.length >= 3
      ? vertices.value.length
      : vertices.value.length - 1

  for (let i = 0; i < segCount; i++) {
    const a = vertices.value[i]
    const b = vertices.value[(i + 1) % vertices.value.length]
    if (!a || !b) continue
    const insertIdx = i === vertices.value.length - 1 ? vertices.value.length : i + 1
    const midLat = Number(((a[1] + b[1]) / 2).toFixed(6))
    const midLng = Number(((a[0] + b[0]) / 2).toFixed(6))

    let midDragged = false
    const midMarker = L.marker([midLat, midLng], {
      draggable: true,
      icon: L.divIcon({
        className: 'spatial-midpoint-badge',
        html: `<div class="flex h-4 w-4 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border border-white/90 bg-white/95 text-[10px] font-black shadow-sm transition hover:scale-125" style="color:${props.accentColor}; outline: 1.5px solid ${props.accentColor}">+</div>`,
        iconSize: [0, 0],
      }),
    })
    midMarker.bindTooltip('Tahan & geser (atau klik) untuk tambah titik di tengah')
    midMarker.on('dragstart', () => {
      midDragged = true
    })
    midMarker.on('drag', (ev: L.LeafletEvent) => {
      const ll = (ev.target as L.Marker).getLatLng()
      const preview = cloneVertices(vertices.value)
      preview.splice(insertIdx, 0, [Number(ll.lng.toFixed(6)), Number(ll.lat.toFixed(6))])
      activeShapeLayer?.setLatLngs(preview.map(([lo, la]) => [la, lo]))
    })
    midMarker.on('dragend', (ev: L.DragEndEvent) => {
      const ll = (ev.target as L.Marker).getLatLng()
      const next = cloneVertices(vertices.value)
      next.splice(insertIdx, 0, [Number(ll.lng.toFixed(6)), Number(ll.lat.toFixed(6))])
      commitVertices(next)
      queueMicrotask(() => {
        midDragged = false
      })
    })
    midMarker.on('click', (ev: L.LeafletMouseEvent) => {
      L.DomEvent.stopPropagation(ev)
      if (midDragged) return
      const next = cloneVertices(vertices.value)
      next.splice(insertIdx, 0, [midLng, midLat])
      commitVertices(next)
    })
    midMarker.addTo(drawGroup)
  }

  vertices.value.forEach(([lng, lat], idx) => {
    const marker = L.marker([lat, lng], {
      draggable: true,
      icon: L.divIcon({
        className: 'spatial-vertex-badge',
        html: `<div class="flex h-5 w-5 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border-2 border-white text-[10px] font-extrabold text-white shadow transition hover:scale-110" style="background-color:${props.accentColor}">${idx + 1}</div>`,
        iconSize: [0, 0],
      }),
    })
    marker.bindTooltip(`Titik #${idx + 1} (seret pindah · klik kanan hapus)`)
    marker.on('drag', (ev: L.LeafletEvent) => {
      const ll = (ev.target as L.Marker).getLatLng()
      const preview = cloneVertices(vertices.value)
      preview[idx] = [Number(ll.lng.toFixed(6)), Number(ll.lat.toFixed(6))]
      activeShapeLayer?.setLatLngs(preview.map(([lo, la]) => [la, lo]))
    })
    marker.on('dragend', (ev: L.DragEndEvent) => {
      const ll = (ev.target as L.Marker).getLatLng()
      const next = cloneVertices(vertices.value)
      next[idx] = [Number(ll.lng.toFixed(6)), Number(ll.lat.toFixed(6))]
      commitVertices(next)
    })
    marker.on('contextmenu', (ev: L.LeafletMouseEvent) => {
      L.DomEvent.preventDefault(ev.originalEvent)
      L.DomEvent.stopPropagation(ev)
      const next = vertices.value.filter((_, i) => i !== idx)
      commitVertices(next)
    })
    marker.addTo(drawGroup!)
  })
}

function clearDrawing() {
  if (vertices.value.length === 0) return
  commitVertices([])
}

function focusKotaLangsa() {
  map?.flyTo([4.474, 97.968], 13, { duration: 0.7 })
}

function focusGampong(lat: number, lng: number) {
  map?.flyTo([lat, lng], 15, { duration: 0.7 })
}

function focusDrawnGeometry() {
  if (!map || vertices.value.length === 0) return
  if (vertices.value.length === 1) {
    const pt = vertices.value[0]
    if (pt) map.flyTo([pt[1], pt[0]], 16, { duration: 0.6 })
    return
  }
  const bounds = L.latLngBounds(vertices.value.map(([lng, lat]) => [lat, lng]))
  map.fitBounds(bounds, { padding: [40, 40], maxZoom: 17 })
}

async function toggleFullscreen(force?: boolean) {
  const next = typeof force === 'boolean' ? force : !isFullscreen.value
  if (next === isFullscreen.value) return
  isFullscreen.value = next
  document.body.style.overflow = next ? 'hidden' : ''
  await nextTick()
  requestAnimationFrame(() => {
    map?.invalidateSize()
  })
}

function handleKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    if (showShortcuts.value) {
      e.preventDefault()
      showShortcuts.value = false
      return
    }
    if (isFullscreen.value) {
      e.preventDefault()
      void toggleFullscreen(false)
    }
    return
  }

  const target = e.target as HTMLElement | null
  const tag = target?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target?.isContentEditable) {
    return
  }

  const keyLower = e.key.toLowerCase()
  if ((e.ctrlKey || e.metaKey) && keyLower === 'z') {
    e.preventDefault()
    if (e.shiftKey) {
      redoAction()
    } else {
      undoAction()
    }
    return
  }

  if ((e.ctrlKey || e.metaKey) && keyLower === 'y') {
    e.preventDefault()
    redoAction()
    return
  }

  if (e.ctrlKey || e.metaKey || e.altKey) return

  if (e.key === 'Backspace' || e.key === 'Delete') {
    if (historyPast.value.length > 0) {
      e.preventDefault()
      undoAction()
    }
  } else if (keyLower === 'm') {
    e.preventDefault()
    interactionMode.value = interactionMode.value === 'draw' ? 'pan' : 'draw'
  } else if (keyLower === 'f') {
    e.preventDefault()
    void toggleFullscreen()
  } else if (keyLower === 'c') {
    e.preventDefault()
    focusDrawnGeometry()
  } else if (keyLower === 'r') {
    e.preventDefault()
    focusKotaLangsa()
  } else if (e.key === '+' || e.key === '=') {
    e.preventDefault()
    map?.zoomIn()
  } else if (e.key === '-') {
    e.preventDefault()
    map?.zoomOut()
  } else if (e.key === '?') {
    e.preventDefault()
    showShortcuts.value = !showShortcuts.value
  }
}

defineExpose({ focusDrawnGeometry, toggleFullscreen, undoAction, redoAction })

onMounted(() => {
  if (!mapEl.value) return
  vertices.value = extractVerticesFromGeometry(props.modelValue)

  map = L.map(mapEl.value, {
    center: [4.474, 97.968],
    zoom: 13,
    zoomControl: false,
  })
  map.getContainer().style.cursor = 'crosshair'

  boundaryGroup = L.layerGroup().addTo(map)
  existingGroup = L.layerGroup().addTo(map)
  previewGroup = L.layerGroup().addTo(map)
  drawGroup = L.layerGroup().addTo(map)

  renderBasemap()
  renderBoundaries()
  renderExistingFeatures()
  renderDrawingOverlay()

  map.on('click', (e: L.LeafletMouseEvent) => {
    if (interactionMode.value !== 'draw') return
    const lng = Number(e.latlng.lng.toFixed(6))
    const lat = Number(e.latlng.lat.toFixed(6))
    if (props.mode === 'point') {
      commitVertices([[lng, lat]])
    } else {
      commitVertices([...vertices.value, [lng, lat]])
    }
  })

  map.on('mousemove', (e: L.LeafletMouseEvent) => {
    renderCursorPreview(e.latlng)
  })
  map.on('mouseout', clearPreview)

  resizeObserver = new ResizeObserver(() => {
    map?.invalidateSize()
  })
  resizeObserver.observe(mapEl.value)
  requestAnimationFrame(() => {
    map?.invalidateSize()
  })

  window.addEventListener('keydown', handleKeyDown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeyDown)
  document.body.style.overflow = ''
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  if (map) {
    map.remove()
    map = null
  }
})

watch(localBasemap, renderBasemap)
watch(() => store.boundaries, renderBoundaries, { deep: true })
watch(() => [props.existingFeatures, props.selectedFeatureId, props.accentColor], renderExistingFeatures, {
  deep: true,
})
watch(
  () => props.modelValue,
  (next) => {
    if (suppressPropSync) return
    vertices.value = extractVerticesFromGeometry(next)
    historyPast.value = []
    historyFuture.value = []
    renderDrawingOverlay()
  },
  { deep: true },
)
watch(
  () => props.mode,
  () => {
    clearPreview()
    renderDrawingOverlay()
  },
)
watch(interactionMode, (next) => {
  if (map) {
    map.getContainer().style.cursor = next === 'draw' ? 'crosshair' : 'grab'
  }
  if (next === 'pan') {
    clearPreview()
  }
})
</script>

<template>
  <div
    :class="
      isFullscreen
        ? 'fixed inset-0 z-[60] flex flex-col bg-[#08172B] shadow-2xl'
        : 'flex flex-col overflow-hidden rounded-xl border border-[#DCE4EE] bg-slate-100 shadow-xs'
    "
  >
    <!-- Strip Lompat Gampong Kota Langsa (1 Baris Gulir Horizontal, Tanpa Menutupi Peta) -->
    <div class="flex items-center gap-1.5 overflow-x-auto border-b border-[#DCE4EE] bg-white px-2.5 py-2 no-scrollbar">
      <button
        type="button"
        class="shrink-0 whitespace-nowrap rounded-lg bg-[#0B1F3A] px-2.5 py-1 text-[10px] font-extrabold text-white transition hover:bg-[#132C4E]"
        @click="focusKotaLangsa"
      >
        Kota Langsa <span class="hidden sm:inline">(R)</span>
      </button>
      <button
        v-for="g in store.gampongs"
        :key="g.id"
        type="button"
        class="shrink-0 whitespace-nowrap rounded-lg border border-[#E5ECF4] bg-[#F8FAFC] px-2.5 py-1 text-[10px] font-bold text-slate-700 transition hover:border-[#BFE0F5] hover:bg-[#F0F7FC] hover:text-[#0E5A8A]"
        @click="g.center ? focusGampong(g.center.lat, g.center.lng) : focusKotaLangsa()"
      >
        {{ g.nama }}
      </button>
    </div>

    <!-- Area Peta dengan tinggi eksplisit / layar penuh & isolasi pane -->
    <div :class="['relative w-full', isFullscreen ? 'min-h-0 flex-1' : `min-h-[340px] ${heightClass}`]">
      <!-- Kontrol Mode Edit, Basemap, Zoom, Pintasan & Layar Penuh (1 Baris Atas) -->
      <div class="pointer-events-none absolute top-2.5 right-2.5 left-2.5 z-20 flex items-center justify-between gap-1.5">
        <div class="pointer-events-auto flex min-w-0 items-center gap-1.5">
          <div class="flex shrink-0 overflow-hidden rounded-xl border border-[#DCE4EE] bg-white/95 shadow-sm backdrop-blur-md">
            <button
              type="button"
              title="Mode Tambah Titik dengan klik peta (M)"
              :class="[
                'flex h-8 items-center gap-1 border-r border-[#DCE4EE] px-2.5 text-[11px] font-bold transition',
                interactionMode === 'draw'
                  ? 'bg-[#0E5A8A] text-white'
                  : 'text-slate-600 hover:bg-[#F4F7FA]',
              ]"
              @click="interactionMode = 'draw'"
            >
              <MousePointerClick class="h-3.5 w-3.5" />
              <span class="hidden md:inline">Tambah Titik</span>
            </button>
            <button
              type="button"
              title="Mode Geser & Edit Halus — klik peta tidak menambah titik (M)"
              :class="[
                'flex h-8 items-center gap-1 px-2.5 text-[11px] font-bold transition',
                interactionMode === 'pan'
                  ? 'bg-[#0B1F3A] text-[#F3D78D]'
                  : 'text-slate-600 hover:bg-[#F4F7FA]',
              ]"
              @click="interactionMode = 'pan'"
            >
              <Hand class="h-3.5 w-3.5" />
              <span class="hidden md:inline">Geser &amp; Edit</span>
            </button>
          </div>

          <select
            v-model="localBasemap"
            class="h-8 max-w-[126px] truncate rounded-xl border border-[#DCE4EE] bg-white/95 px-2 text-[11px] font-bold text-[#0B1F3A] shadow-sm backdrop-blur-md focus:border-[#0E5A8A] focus:outline-none sm:max-w-none sm:px-2.5"
          >
            <option v-for="bm in basemapOptions" :key="bm.id" :value="bm.id">
              {{ bm.label }}
            </option>
          </select>
        </div>

        <div class="pointer-events-auto flex shrink-0 items-center gap-1.5">
          <div class="flex overflow-hidden rounded-xl border border-[#DCE4EE] bg-white/95 shadow-sm backdrop-blur-md">
            <button
              type="button"
              title="Perbesar peta (+)"
              class="flex h-8 w-8 items-center justify-center border-r border-[#DCE4EE] text-[#0B1F3A] transition hover:bg-[#F4F7FA]"
              @click="map?.zoomIn()"
            >
              <Plus class="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              title="Perkecil peta (-)"
              class="flex h-8 w-8 items-center justify-center text-[#0B1F3A] transition hover:bg-[#F4F7FA]"
              @click="map?.zoomOut()"
            >
              <Minus class="h-3.5 w-3.5" />
            </button>
          </div>

          <button
            type="button"
            title="Pintasan Keyboard (?)"
            :class="[
              'hidden h-8 items-center gap-1 rounded-xl border px-2.5 text-[11px] font-bold shadow-sm backdrop-blur-md transition sm:flex',
              showShortcuts
                ? 'border-[#0E5A8A] bg-[#0E5A8A] text-white'
                : 'border-[#DCE4EE] bg-white/95 text-[#0B1F3A] hover:bg-[#F4F7FA]',
            ]"
            @click="showShortcuts = !showShortcuts"
          >
            <Keyboard class="h-3.5 w-3.5" />
            <span class="hidden md:inline">Pintasan</span>
          </button>

          <button
            type="button"
            :title="isFullscreen ? 'Keluar Layar Penuh (Esc)' : 'Perbesar Peta Layar Penuh (F)'"
            :class="[
              'flex h-8 items-center gap-1 rounded-xl border px-2.5 text-[11px] font-extrabold shadow-sm backdrop-blur-md transition',
              isFullscreen
                ? 'border-[#C89B3C] bg-[#0B1F3A] text-[#F3D78D] hover:bg-[#132C4E]'
                : 'border-[#DCE4EE] bg-white/95 text-[#0B1F3A] hover:bg-[#F0F7FC] hover:text-[#0E5A8A]',
            ]"
            @click="toggleFullscreen()"
          >
            <Minimize2 v-if="isFullscreen" class="h-3.5 w-3.5" />
            <Maximize2 v-else class="h-3.5 w-3.5" />
            <span class="hidden sm:inline">{{ isFullscreen ? 'Selesai (Esc)' : 'Layar Penuh (F)' }}</span>
            <span class="sm:hidden">{{ isFullscreen ? 'Tutup' : 'Penuh' }}</span>
          </button>
        </div>
      </div>

      <!-- Popover Daftar Pintasan Keyboard -->
      <div
        v-if="showShortcuts"
        class="gov-card absolute top-14 right-2.5 z-30 w-72 border-[#DCE4EE] p-3.5 shadow-xl"
      >
        <div class="mb-2 flex items-center justify-between border-b border-[#DCE4EE] pb-2">
          <div class="flex items-center gap-1.5 text-xs font-extrabold text-[#0B1F3A]">
            <Keyboard class="h-3.5 w-3.5 text-[#0E5A8A]" />
            <span>Pintasan Edit Peta</span>
          </div>
          <button
            type="button"
            class="rounded p-0.5 text-slate-400 hover:bg-slate-100 hover:text-[#0B1F3A]"
            @click="showShortcuts = false"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>
        <div class="space-y-1.5 text-[11px]">
          <div
            v-for="item in shortcutList"
            :key="item.keys"
            class="flex items-center justify-between gap-2"
          >
            <span class="text-slate-600">{{ item.label }}</span>
            <kbd class="font-mono-tabular shrink-0 rounded border border-[#DCE4EE] bg-[#F8FAFC] px-1.5 py-0.5 text-[10px] font-bold text-[#0B1F3A]">
              {{ item.keys }}
            </kbd>
          </div>
        </div>
      </div>

      <!-- Canvas Leaflet terisolasi penuh -->
      <div class="map-wrapper-isolate h-full w-full">
        <div ref="mapEl" class="h-full w-full" />
      </div>
    </div>

    <!-- Footer Kontrol Digitasi -->
    <div class="flex flex-wrap items-center justify-between gap-2 border-t border-[#DCE4EE] bg-[#F8FAFC] px-3.5 py-2.5 text-xs">
      <div class="flex flex-wrap items-center gap-2.5">
        <span
          class="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[10px] font-extrabold text-white shadow-2xs"
          :style="{ backgroundColor: accentColor }"
        >
          {{
            mode === 'point'
              ? 'Mode Pinpoint'
              : mode === 'line'
                ? 'Mode Jalur / Garis'
                : 'Mode Area Poligon'
          }}
        </span>
        <span class="font-mono-tabular text-[11px] font-semibold text-[#0B1F3A]">
          {{ liveMeasureText }}
        </span>
        <span v-if="isFullscreen" class="hidden text-[11px] font-medium text-slate-500 md:inline">
          · Tekan <kbd class="rounded border border-slate-300 bg-white px-1 text-[10px] font-bold text-[#0B1F3A]">Esc</kbd> untuk kembali ke form
        </span>
      </div>

      <div class="flex flex-wrap items-center gap-1.5">
        <button
          v-if="vertices.length > 0"
          type="button"
          title="Fokus kamera ke gambar (C)"
          class="gov-btn-secondary px-2.5 py-1 text-[11px]"
          @click="focusDrawnGeometry"
        >
          <LocateFixed class="h-3.5 w-3.5" />
          <span>Fokus</span>
        </button>

        <button
          type="button"
          title="Urungkan perubahan (Ctrl+Z)"
          :disabled="historyPast.length === 0"
          class="gov-btn-secondary px-2.5 py-1 text-[11px]"
          @click="undoAction"
        >
          <Undo2 class="h-3.5 w-3.5" />
          <span>Undo</span>
          <span class="hidden text-[10px] text-slate-400 sm:inline">(Ctrl+Z)</span>
        </button>

        <button
          type="button"
          title="Ulangi perubahan (Ctrl+Y)"
          :disabled="historyFuture.length === 0"
          class="gov-btn-secondary px-2.5 py-1 text-[11px]"
          @click="redoAction"
        >
          <Redo2 class="h-3.5 w-3.5" />
          <span>Redo</span>
          <span class="hidden text-[10px] text-slate-400 sm:inline">(Ctrl+Y)</span>
        </button>

        <button
          v-if="vertices.length > 0"
          type="button"
          title="Bersihkan seluruh gambar (bisa di-Undo dengan Ctrl+Z)"
          class="gov-btn-danger px-2.5 py-1 text-[11px]"
          @click="clearDrawing"
        >
          <Trash2 class="h-3.5 w-3.5" />
          <span>Hapus Gambar</span>
        </button>
      </div>
    </div>
  </div>
</template>
