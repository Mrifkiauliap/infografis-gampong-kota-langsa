<script setup lang="ts">
import {
  Crosshair,
  FolderTree,
  Pencil,
  Plus,
  Trash2,
  Upload,
} from 'lucide-vue-next'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import SpatialDrawMap from '@/components/SpatialDrawMap.vue'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'
import type { AdminFeatureRecord, GeoJSONGeometry, LayerSummary } from '@/types/api'
import {
  calculatePolygonAreaSqMeters,
  calculatePolylineLengthMeters,
  formatArea,
  formatDistance,
  geometryTypeLabel,
} from '@/utils/spatial'

const auth = useAuthStore()
const store = useDashboardStore()

const drawMapRef = ref<InstanceType<typeof SpatialDrawMap> | null>(null)
const layers = ref<LayerSummary[]>([])
const selectedLayerId = ref<number>(0)
const features = ref<AdminFeatureRecord[]>([])
const loadingFeatures = ref(false)
const saving = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const mixedMode = ref<'point' | 'polygon' | 'line'>('point')
const editingFeatureId = ref<number | null>(null)

const showImport = ref(false)
const importFileText = ref('')
const importReplaceExisting = ref(false)
const importing = ref(false)

const form = reactive<{
  gampong_id: number | null
  nama: string
  deskripsi: string
  recorded_at: string
  geometry: GeoJSONGeometry | null
  attributes: Record<string, string | number | null>
  extra_rekomendasi: string
}>({
  gampong_id: null,
  nama: '',
  deskripsi: '',
  recorded_at: new Date().toISOString().slice(0, 10),
  geometry: null,
  attributes: {},
  extra_rekomendasi: '',
})

const selectedLayer = computed(
  () => layers.value.find((l) => l.id === selectedLayerId.value) ?? null,
)

const drawMode = computed<'point' | 'polygon' | 'line'>(() => {
  const gt = selectedLayer.value?.geometry_type
  if (gt === 'point' || gt === 'polygon' || gt === 'line') return gt
  return mixedMode.value
})

const categoryGroups = computed(() => {
  const flat: Array<{ label: string; layers: LayerSummary[] }> = []
  const byCat = new Map<number, LayerSummary[]>()
  for (const l of layers.value) {
    const cid = l.category_id ?? 0
    const arr = byCat.get(cid) ?? []
    arr.push(l)
    byCat.set(cid, arr)
  }
  const cats = store.bootstrap?.layer_categories ?? []
  for (const c of cats) {
    const list = byCat.get(c.id) ?? []
    if (list.length > 0) {
      flat.push({
        label: `${c.parent_id ? '↳ ' : ''}${c.nama}`,
        layers: list,
      })
    }
  }
  if (flat.length === 0 && layers.value.length > 0) {
    flat.push({ label: 'Semua Indikator', layers: layers.value })
  }
  return flat
})

const liveSummaryMetric = computed(() => {
  const g = form.geometry
  if (!g) return ''
  if (g.type === 'LineString' && Array.isArray(g.coordinates)) {
    const m = calculatePolylineLengthMeters(g.coordinates as Array<[number, number]>)
    return m > 0 ? `Panjang terukur di peta: ${formatDistance(m)}` : ''
  }
  if (g.type === 'Polygon' && Array.isArray(g.coordinates)) {
    const outer = (g.coordinates as Array<Array<[number, number]>>)[0]
    if (outer && outer.length >= 3) {
      const sqm = calculatePolygonAreaSqMeters(outer)
      return sqm > 0 ? `Luas terukur di peta: ${formatArea(sqm)}` : ''
    }
  }
  return ''
})

function initFormAttributes(layer: LayerSummary | null, existing?: Record<string, unknown>) {
  const attrs: Record<string, string | number | null> = {}
  for (const tpl of layer?.default_attributes || []) {
    const val = existing?.[tpl.key]
    attrs[tpl.key] = val !== undefined && val !== null ? (val as string | number) : ''
  }
  form.attributes = attrs
  form.extra_rekomendasi = existing?.rekomendasi ? String(existing.rekomendasi) : ''
}

function resetFeatureForm() {
  editingFeatureId.value = null
  form.gampong_id = null
  form.nama = ''
  form.deskripsi = ''
  form.recorded_at = new Date().toISOString().slice(0, 10)
  form.geometry = null
  initFormAttributes(selectedLayer.value)
}

function startEditFeature(feat: AdminFeatureRecord) {
  editingFeatureId.value = feat.id
  form.gampong_id = feat.gampong_id
  form.nama = feat.nama
  form.deskripsi = feat.deskripsi || ''
  form.recorded_at = feat.recorded_at ? String(feat.recorded_at).slice(0, 10) : ''
  form.geometry = feat.geometry

  if (selectedLayer.value?.geometry_type === 'mixed') {
    if (feat.geometry?.type === 'Point') mixedMode.value = 'point'
    else if (feat.geometry?.type === 'LineString') mixedMode.value = 'line'
    else mixedMode.value = 'polygon'
  }

  const rawProps = (feat.properties ?? {}) as Record<string, unknown>
  const nestedAttrs =
    rawProps.attributes && typeof rawProps.attributes === 'object'
      ? (rawProps.attributes as Record<string, unknown>)
      : rawProps
  initFormAttributes(selectedLayer.value, { ...nestedAttrs, ...rawProps })
  queueMicrotask(() => {
    drawMapRef.value?.focusDrawnGeometry()
  })
}

async function loadLayersAndFeatures() {
  errorMessage.value = ''
  try {
    const all = await api.listAllLayers()
    layers.value = all
    if (!selectedLayerId.value && all[0]) {
      selectedLayerId.value = all[0].id
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal memuat daftar indikator'
  }
}

async function loadFeaturesForSelected() {
  if (!selectedLayerId.value) return
  loadingFeatures.value = true
  errorMessage.value = ''
  try {
    features.value = await api.listLayerFeaturesAdmin(selectedLayerId.value)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal memuat fitur spasial'
  } finally {
    loadingFeatures.value = false
  }
}

async function saveFeature() {
  if (!selectedLayer.value) return
  if (!form.geometry) {
    errorMessage.value =
      drawMode.value === 'point'
        ? 'Klik lokasi pinpoint pada peta Kota Langsa terlebih dahulu.'
        : drawMode.value === 'line'
          ? 'Klik minimal 2 titik pada peta untuk membentuk jalur garis.'
          : 'Klik minimal 3 titik sudut pada peta untuk membentuk area poligon.'
    return
  }

  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    const cleanedAttrs: Record<string, unknown> = {}
    for (const [k, v] of Object.entries(form.attributes)) {
      if (v !== '' && v !== null && v !== undefined) {
        cleanedAttrs[k] = v
      }
    }
    if (form.extra_rekomendasi.trim()) {
      cleanedAttrs.rekomendasi = form.extra_rekomendasi.trim()
    }

    const payload = {
      layer_id: selectedLayer.value.id,
      gampong_id: form.gampong_id,
      nama: form.nama.trim(),
      deskripsi: form.deskripsi.trim(),
      geometry: form.geometry,
      properties: cleanedAttrs,
      recorded_at: form.recorded_at || undefined,
    }

    if (editingFeatureId.value) {
      await api.updateFeature(editingFeatureId.value, payload)
      successMessage.value = 'Fitur spasial berhasil diperbarui'
    } else {
      await api.createFeature(payload)
      successMessage.value = 'Fitur spasial baru berhasil disimpan ke peta'
    }

    await loadFeaturesForSelected()
    await store.reloadLayer(selectedLayer.value.slug)
    resetFeatureForm()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan fitur spasial'
  } finally {
    saving.value = false
  }
}

async function deleteFeature(feat: AdminFeatureRecord) {
  if (!window.confirm(`Hapus fitur "${feat.nama}" dari peta?`)) return
  errorMessage.value = ''
  successMessage.value = ''
  try {
    await api.deleteFeature(feat.id)
    successMessage.value = `Fitur "${feat.nama}" dihapus`
    if (editingFeatureId.value === feat.id) {
      resetFeatureForm()
    }
    await loadFeaturesForSelected()
    if (selectedLayer.value) {
      await store.reloadLayer(selectedLayer.value.slug)
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menghapus fitur'
  }
}

function handleGeoJSONFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    importFileText.value = typeof reader.result === 'string' ? reader.result : ''
  }
  reader.readAsText(file)
}

async function submitGeoJSONImport() {
  if (!selectedLayer.value || !importFileText.value.trim()) return
  importing.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    const parsed = JSON.parse(importFileText.value) as Record<string, unknown>
    const res = await api.importLayerGeoJSON(
      selectedLayer.value.id,
      parsed,
      importReplaceExisting.value,
    )
    successMessage.value = `${res.imported_count} fitur GeoJSON berhasil diimpor`
    showImport.value = false
    importFileText.value = ''
    await loadFeaturesForSelected()
    await store.reloadLayer(selectedLayer.value.slug)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal mengimpor GeoJSON'
  } finally {
    importing.value = false
  }
}

watch(selectedLayerId, () => {
  resetFeatureForm()
  void loadFeaturesForSelected()
})

onMounted(loadLayersAndFeatures)
</script>

<template>
  <div class="space-y-4">
    <!-- Bar Pemilihan Indikator & Aksi -->
    <div class="gov-card flex flex-col gap-3 p-4 lg:flex-row lg:items-end lg:justify-between">
      <div class="flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:items-end">
        <div class="min-w-0 flex-1">
          <label class="gov-label uppercase">Indikator Tujuan Digitasi</label>
          <select v-model.number="selectedLayerId" class="gov-select font-bold">
            <optgroup v-for="grp in categoryGroups" :key="grp.label" :label="grp.label">
              <option v-for="l in grp.layers" :key="l.id" :value="l.id">
                {{ l.nama }} [{{ geometryTypeLabel(l.geometry_type) }}]
              </option>
            </optgroup>
          </select>
        </div>

        <div v-if="selectedLayer?.geometry_type === 'mixed'" class="space-y-1">
          <div class="text-[11px] font-bold text-slate-600 uppercase">Mode Gambar</div>
          <div class="flex overflow-hidden rounded-xl border border-[#DCE4EE] bg-[#F8FAFC] text-xs font-bold">
            <button
              v-for="m in (['point', 'polygon', 'line'] as const)"
              :key="m"
              type="button"
              :class="[
                'flex-1 px-3 py-1.5 transition sm:flex-none',
                mixedMode === m ? 'bg-[#0E5A8A] text-white' : 'text-slate-700 hover:bg-white',
              ]"
              @click="mixedMode = m; form.geometry = null"
            >
              {{ geometryTypeLabel(m) }}
            </button>
          </div>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2 lg:shrink-0">
        <RouterLink
          v-if="auth.hasPermission('layers:manage')"
          to="/admin/indikator"
          class="gov-btn-secondary flex-1 justify-center sm:flex-none"
        >
          <FolderTree class="h-3.5 w-3.5" />
          <span>Kelola Indikator</span>
        </RouterLink>

        <button
          v-if="auth.hasPermission('imports:run')"
          type="button"
          class="gov-btn-navy flex-1 justify-center sm:flex-none"
          @click="showImport = !showImport"
        >
          <Upload class="h-3.5 w-3.5" />
          <span>Import GeoJSON</span>
        </button>
      </div>
    </div>

    <div v-if="errorMessage" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs font-bold text-red-700">
      {{ errorMessage }}
    </div>
    <div v-if="successMessage" class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-bold text-emerald-700">
      {{ successMessage }}
    </div>

    <!-- Panel Import GeoJSON -->
    <div v-if="showImport" class="gov-card border-l-4 border-l-[#0B1F3A] bg-[#F8FAFC] p-4 text-xs space-y-3">
      <div class="flex items-center justify-between">
        <h3 class="font-extrabold text-[#0B1F3A]">Import GeoJSON Massal ke "{{ selectedLayer?.nama }}"</h3>
        <button type="button" class="text-xs font-bold text-slate-500 hover:text-[#0B1F3A]" @click="showImport = false">
          Tutup
        </button>
      </div>
      <div class="grid gap-3 sm:grid-cols-2">
        <div>
          <label class="gov-label">Pilih File .geojson / .json</label>
          <input type="file" accept=".geojson,.json" class="w-full text-xs" @change="handleGeoJSONFileChange" />
        </div>
        <div class="flex items-end pb-1">
          <label class="flex cursor-pointer items-center gap-2 font-bold text-slate-700">
            <input v-model="importReplaceExisting" type="checkbox" class="rounded border-slate-300 accent-[#0E5A8A]" />
            <span>Timpa fitur lama indikator ini</span>
          </label>
        </div>
      </div>
      <textarea
        v-model="importFileText"
        rows="4"
        placeholder='{"type":"FeatureCollection","features":[...]}'
        class="gov-textarea font-mono-tabular text-[11px]"
      />
      <div class="flex justify-end">
        <button
          type="button"
          :disabled="importing || !importFileText.trim()"
          class="gov-btn-primary"
          @click="submitGeoJSONImport"
        >
          {{ importing ? 'Mengimpor...' : 'Mulai Import GeoJSON' }}
        </button>
      </div>
    </div>

    <!-- Workspace 2 Kolom: Peta Kota Langsa + Form Detail -->
    <div class="grid gap-5 lg:grid-cols-12">
      <div class="space-y-2.5 lg:col-span-7">
        <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[#BFE0F5] border-l-4 border-l-[#0E5A8A] bg-[#F0F7FC] px-3.5 py-2.5 text-xs text-[#0B1F3A]">
          <div>
            <span v-if="drawMode === 'polygon'">
              <strong>Panduan Poligon ({{ selectedLayer?.nama }}):</strong>
              Klik satu per satu titik sudut area pada peta Kota Langsa (min. 3 titik). Seret titik angka atau klik kanan untuk menghapus titik.
            </span>
            <span v-else-if="drawMode === 'point'">
              <strong>Panduan Pinpoint ({{ selectedLayer?.nama }}):</strong>
              Klik lokasi sasaran pada peta Kota Langsa untuk menaruh pin, atau seret pin untuk geser koordinat.
            </span>
            <span v-else>
              <strong>Panduan Jalur Garis ({{ selectedLayer?.nama }}):</strong>
              Klik berurutan mengikuti ruas jalan, sungai, atau saluran drainase (min. 2 titik).
            </span>
          </div>
          <span class="font-mono-tabular hidden shrink-0 rounded-md border border-[#BFE0F5] bg-white px-2 py-0.5 text-[10px] font-bold text-[#0E5A8A] sm:inline-block">
            F: Layar Penuh · Ctrl+Z/Y: Undo/Redo
          </span>
        </div>

        <SpatialDrawMap
          ref="drawMapRef"
          :mode="drawMode"
          v-model="form.geometry"
          :accent-color="selectedLayer?.color_hex || '#0E5A8A'"
          :existing-features="features"
          :selected-feature-id="editingFeatureId"
          height-class="h-[490px]"
          @select-feature="startEditFeature"
        />
      </div>

      <section class="gov-card p-5 lg:col-span-5">
        <div class="mb-3 flex items-center justify-between border-b border-[#DCE4EE] pb-3">
          <div>
            <h2 class="text-sm font-extrabold text-[#0B1F3A]">
              {{ editingFeatureId ? 'Edit Fitur Spasial' : 'Tambah Fitur Spasial Baru' }}
            </h2>
            <p class="text-[11px] text-slate-500">
              {{ selectedLayer?.description || 'Lengkapi nama lokasi, wilayah gampong, dan atribut pengamatan.' }}
            </p>
          </div>
          <button
            v-if="editingFeatureId"
            type="button"
            class="gov-btn-secondary px-2.5 py-1 text-[11px]"
            @click="resetFeatureForm"
          >
            <Plus class="h-3 w-3" />
            <span>Baru</span>
          </button>
        </div>

        <form class="space-y-3 text-xs" @submit.prevent="saveFeature">
          <div
            v-if="liveSummaryMetric"
            class="font-mono-tabular rounded-xl border border-teal-200 bg-teal-50 px-3 py-2 font-bold text-teal-800"
          >
            {{ liveSummaryMetric }}
          </div>

          <div>
            <label class="gov-label">Nama Lokasi / Fitur *</label>
            <input
              v-model="form.nama"
              type="text"
              required
              placeholder="Misal: Sabuk Hijau Mangrove Muara Alue Dua"
              class="gov-input"
            />
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Gampong Terkait</label>
              <select v-model="form.gampong_id" class="gov-select">
                <option :value="null">— Lintas Wilayah Kota Langsa —</option>
                <option v-for="g in store.gampongs" :key="g.id" :value="g.id">
                  {{ g.nama }}
                </option>
              </select>
            </div>
            <div>
              <label class="gov-label">Tanggal Pencatatan</label>
              <input v-model="form.recorded_at" type="date" class="gov-input font-mono-tabular" />
            </div>
          </div>

          <!-- Atribut Kustom Otomatis dari Template Indikator -->
          <div
            v-if="selectedLayer?.default_attributes && selectedLayer.default_attributes.length > 0"
            class="space-y-2.5 rounded-xl border border-[#DCE4EE] bg-[#F8FAFC] p-3.5"
          >
            <div class="text-[11px] font-extrabold text-[#0B1F3A] uppercase">
              Atribut Khusus {{ selectedLayer.nama }}
            </div>
            <div class="grid gap-2.5 sm:grid-cols-2">
              <div v-for="tpl in selectedLayer.default_attributes" :key="tpl.key">
                <label class="gov-label">
                  {{ tpl.label }}{{ tpl.unit ? ` (${tpl.unit})` : '' }}
                </label>
                <input
                  v-if="tpl.type === 'number'"
                  v-model.number="form.attributes[tpl.key]"
                  type="number"
                  step="any"
                  class="gov-input tabular-nums"
                />
                <input
                  v-else
                  v-model="form.attributes[tpl.key]"
                  type="text"
                  class="gov-input"
                />
              </div>
            </div>
          </div>

          <div>
            <label class="gov-label">Uraian Kondisi Lapangan</label>
            <textarea
              v-model="form.deskripsi"
              rows="3"
              placeholder="Catatan hasil survei atau kondisi lapangan..."
              class="gov-textarea"
            />
          </div>

          <div>
            <label class="gov-label">Rekomendasi Tindak Lanjut (Opsional)</label>
            <input
              v-model="form.extra_rekomendasi"
              type="text"
              placeholder="Misal: Normalisasi sedimentasi & pasang pintu air"
              class="gov-input"
            />
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <button type="button" class="gov-btn-secondary" @click="resetFeatureForm">
              Reset Form
            </button>
            <button type="submit" :disabled="saving" class="gov-btn-primary">
              {{ saving ? 'Menyimpan...' : editingFeatureId ? 'Simpan Perubahan' : 'Simpan ke Peta' }}
            </button>
          </div>
        </form>
      </section>
    </div>

    <!-- Tabel Daftar Fitur pada Indikator -->
    <section class="gov-card p-5">
      <div class="mb-3 flex items-center justify-between">
        <h3 class="text-sm font-extrabold text-[#0B1F3A]">
          Daftar Fitur "{{ selectedLayer?.nama || '-' }}" ({{ features.length }})
        </h3>
        <span v-if="loadingFeatures" class="text-xs text-slate-400">Memuat...</span>
      </div>

      <div v-if="features.length === 0 && !loadingFeatures" class="rounded-xl border border-dashed border-[#CBD5E1] bg-[#F8FAFC] py-8 text-center text-xs text-slate-500">
        Belum ada fitur pada indikator ini. Klik peta Kota Langsa di atas untuk mulai menggambar.
      </div>

      <div v-else class="overflow-x-auto rounded-xl border border-[#DCE4EE]">
        <table class="gov-table">
          <thead>
            <tr>
              <th>Nama Fitur</th>
              <th>Gampong</th>
              <th>Geometri</th>
              <th>Tanggal Pantau</th>
              <th class="text-right">Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="f in features"
              :key="f.id"
              :class="editingFeatureId === f.id ? 'bg-[#F0F7FC]' : ''"
            >
              <td class="font-bold text-[#0B1F3A]">
                <div>{{ f.nama }}</div>
                <div v-if="f.deskripsi" class="max-w-md truncate text-[11px] font-normal text-slate-500">
                  {{ f.deskripsi }}
                </div>
              </td>
              <td class="text-slate-600">{{ f.gampong_slug || 'Kota Langsa' }}</td>
              <td>
                <span class="rounded-full border border-[#DCE4EE] bg-[#F8FAFC] px-2.5 py-0.5 text-[10px] font-bold text-[#0B1F3A]">
                  {{ geometryTypeLabel(f.geometry_type) }}
                </span>
              </td>
              <td class="font-mono-tabular text-[11px] text-slate-500">
                {{ f.recorded_at ? String(f.recorded_at).slice(0, 10) : '-' }}
              </td>
              <td class="text-right">
                <div class="inline-flex items-center gap-1.5">
                  <button
                    type="button"
                    title="Edit & Fokus di Peta"
                    class="gov-btn-secondary px-2.5 py-1 text-[11px]"
                    @click="startEditFeature(f)"
                  >
                    <Crosshair class="h-3 w-3" />
                    <Pencil class="h-3 w-3" />
                    <span>Edit</span>
                  </button>
                  <button
                    type="button"
                    title="Hapus fitur"
                    class="gov-btn-danger p-1.5"
                    @click="deleteFeature(f)"
                  >
                    <Trash2 class="h-3.5 w-3.5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
