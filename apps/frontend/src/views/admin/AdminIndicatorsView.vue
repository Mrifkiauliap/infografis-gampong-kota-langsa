<script setup lang="ts">
import {
  FolderPlus,
  FolderTree,
  Layers,
  MapPin,
  Pencil,
  Pentagon,
  Plus,
  Route,
  Trash2,
} from 'lucide-vue-next'
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '@/services/api'
import { useDashboardStore } from '@/stores/dashboard'
import type { LayerAttributeTemplate, LayerCategoryItem, LayerSummary } from '@/types/api'
import { buildCategoryTree, geometryTypeLabel, type CategoryTreeNode } from '@/utils/spatial'

const store = useDashboardStore()

const categories = ref<LayerCategoryItem[]>([])
const layers = ref<LayerSummary[]>([])
const loading = ref(false)
const saving = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const activeTab = ref<'layer' | 'category'>('layer')

const categoryForm = reactive<{
  id: number | null
  parent_id: number | null
  nama: string
  slug: string
  icon_key: string
  description: string
  sort_order: number
}>({
  id: null,
  parent_id: null,
  nama: '',
  slug: '',
  icon_key: 'folder',
  description: '',
  sort_order: 0,
})

const layerForm = reactive<{
  id: number | null
  category_id: number
  nama: string
  slug: string
  geometry_type: 'polygon' | 'line' | 'point' | 'mixed'
  color_hex: string
  icon_key: string
  description: string
  default_visible: boolean
  is_active: boolean
  sort_order: number
  default_attributes: LayerAttributeTemplate[]
}>({
  id: null,
  category_id: 0,
  nama: '',
  slug: '',
  geometry_type: 'polygon',
  color_hex: '#0284c7',
  icon_key: 'layers',
  description: '',
  default_visible: false,
  is_active: true,
  sort_order: 0,
  default_attributes: [],
})

const treeNodes = computed<CategoryTreeNode[]>(() => {
  const grouped = categories.value.map((c) => ({
    ...c,
    layers: layers.value.filter((l) => l.category_id === c.id),
  }))
  return buildCategoryTree(grouped)
})

const flatTreeRows = computed(() => {
  const rows: Array<{ node: CategoryTreeNode; depth: number }> = []
  const walk = (nodes: CategoryTreeNode[], depth: number) => {
    for (const n of nodes) {
      rows.push({ node: n, depth })
      walk(n.children, depth + 1)
    }
  }
  walk(treeNodes.value, 0)
  return rows
})

const parentCategoryOptions = computed(() =>
  categories.value.filter((c) => c.id !== categoryForm.id),
)

const colorPresets = [
  '#dc2626',
  '#ea580c',
  '#d97706',
  '#16a34a',
  '#0d9488',
  '#0284c7',
  '#2563eb',
  '#7c3aed',
  '#db2777',
]

const geometryCards = [
  {
    value: 'polygon' as const,
    label: 'Poligon (Area)',
    hint: 'Titik sudut area: mangrove, abrasi, lahan.',
    icon: Pentagon,
  },
  {
    value: 'point' as const,
    label: 'Pinpoint (Lokasi)',
    hint: 'Titik lokasi: fasilitas, pos pantau, evakuasi.',
    icon: MapPin,
  },
  {
    value: 'line' as const,
    label: 'Garis (Jalur)',
    hint: 'Rute memanjang: jalan, drainase, tanggul.',
    icon: Route,
  },
  {
    value: 'mixed' as const,
    label: 'Campuran',
    hint: 'Mendukung gabungan titik, garis, dan poligon.',
    icon: Layers,
  },
]

async function loadAll() {
  loading.value = true
  errorMessage.value = ''
  try {
    const [cats, lys] = await Promise.all([api.listLayerCategories(), api.listAllLayers()])
    categories.value = cats
    layers.value = lys
    if (!layerForm.category_id && cats[0]) {
      layerForm.category_id = cats[0].id
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal memuat kategori & indikator'
  } finally {
    loading.value = false
  }
}

function resetCategoryForm() {
  categoryForm.id = null
  categoryForm.parent_id = null
  categoryForm.nama = ''
  categoryForm.slug = ''
  categoryForm.icon_key = 'folder'
  categoryForm.description = ''
  categoryForm.sort_order = categories.value.length + 1
  activeTab.value = 'category'
}

function editCategory(cat: LayerCategoryItem | CategoryTreeNode) {
  categoryForm.id = cat.id
  categoryForm.parent_id = cat.parent_id
  categoryForm.nama = cat.nama
  categoryForm.slug = cat.slug
  categoryForm.icon_key = cat.icon_key || 'folder'
  categoryForm.description = cat.description || ''
  categoryForm.sort_order = cat.sort_order
  activeTab.value = 'category'
}

async function saveCategory() {
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    const payload = {
      parent_id: categoryForm.parent_id,
      nama: categoryForm.nama.trim(),
      slug: categoryForm.slug.trim() || undefined,
      icon_key: categoryForm.icon_key.trim() || 'folder',
      description: categoryForm.description.trim(),
      sort_order: Number(categoryForm.sort_order) || 0,
    }
    if (categoryForm.id) {
      await api.updateLayerCategory(categoryForm.id, payload)
      successMessage.value = 'Kategori diperbarui'
    } else {
      await api.createLayerCategory(payload)
      successMessage.value = 'Kategori baru berhasil ditambahkan'
    }
    await loadAll()
    await store.refreshBootstrap()
    resetCategoryForm()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan kategori'
  } finally {
    saving.value = false
  }
}

async function removeCategory(cat: LayerCategoryItem | CategoryTreeNode) {
  if (!window.confirm(`Hapus kategori "${cat.nama}"?`)) return
  errorMessage.value = ''
  successMessage.value = ''
  try {
    await api.deleteLayerCategory(cat.id)
    successMessage.value = `Kategori "${cat.nama}" dihapus`
    await loadAll()
    await store.refreshBootstrap()
    if (categoryForm.id === cat.id) resetCategoryForm()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menghapus kategori'
  }
}

function resetLayerForm() {
  layerForm.id = null
  layerForm.category_id = categories.value[0]?.id ?? 0
  layerForm.nama = ''
  layerForm.slug = ''
  layerForm.geometry_type = 'polygon'
  layerForm.color_hex = '#0284c7'
  layerForm.icon_key = 'layers'
  layerForm.description = ''
  layerForm.default_visible = false
  layerForm.is_active = true
  layerForm.sort_order = layers.value.length + 1
  layerForm.default_attributes = []
  activeTab.value = 'layer'
}

function editLayer(l: LayerSummary) {
  layerForm.id = l.id
  layerForm.category_id = l.category_id ?? categories.value[0]?.id ?? 0
  layerForm.nama = l.nama
  layerForm.slug = l.slug
  layerForm.geometry_type = l.geometry_type
  layerForm.color_hex = l.color_hex || '#0284c7'
  layerForm.icon_key = l.icon_key || 'layers'
  layerForm.description = l.description || ''
  layerForm.default_visible = l.default_visible
  layerForm.is_active = l.is_active ?? true
  layerForm.sort_order = l.sort_order ?? 0
  layerForm.default_attributes = (l.default_attributes || []).map((a) => ({
    key: a.key,
    label: a.label,
    unit: a.unit || '',
    type: a.type || 'text',
  }))
  activeTab.value = 'layer'
}

function addAttributeTemplate() {
  layerForm.default_attributes.push({
    key: '',
    label: '',
    unit: '',
    type: 'text',
  })
}

function removeAttributeTemplate(idx: number) {
  layerForm.default_attributes.splice(idx, 1)
}

async function saveLayer() {
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    const cleanedAttrs = layerForm.default_attributes
      .filter((a) => a.key.trim() && a.label.trim())
      .map((a) => ({
        key: a.key.trim().toLowerCase().replace(/[^a-z0-9_]+/g, '_'),
        label: a.label.trim(),
        unit: (a.unit || '').trim(),
        type: a.type || 'text',
      }))

    const payload = {
      category_id: Number(layerForm.category_id),
      nama: layerForm.nama.trim(),
      slug: layerForm.slug.trim() || undefined,
      geometry_type: layerForm.geometry_type,
      color_hex: layerForm.color_hex.trim() || '#0284c7',
      icon_key: layerForm.icon_key.trim() || 'layers',
      description: layerForm.description.trim(),
      default_attributes: cleanedAttrs,
      default_visible: layerForm.default_visible,
      is_active: layerForm.is_active,
      sort_order: Number(layerForm.sort_order) || 0,
    }

    if (layerForm.id) {
      await api.updateLayer(layerForm.id, payload)
      successMessage.value = 'Indikator spasial diperbarui'
    } else {
      await api.createLayer(payload)
      successMessage.value = 'Indikator kustom baru berhasil dibuat'
    }
    await loadAll()
    await store.refreshBootstrap()
    resetLayerForm()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan indikator'
  } finally {
    saving.value = false
  }
}

async function removeLayer(l: LayerSummary) {
  if (!window.confirm(`Hapus indikator "${l.nama}" beserta fitur di dalamnya?`)) return
  errorMessage.value = ''
  successMessage.value = ''
  try {
    await api.deleteLayer(l.id)
    successMessage.value = `Indikator "${l.nama}" dihapus`
    await loadAll()
    await store.refreshBootstrap()
    if (layerForm.id === l.id) resetLayerForm()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menghapus indikator'
  }
}

onMounted(loadAll)
</script>

<template>
  <div class="space-y-4">
    <div v-if="errorMessage" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs font-bold text-red-700">
      {{ errorMessage }}
    </div>
    <div v-if="successMessage" class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-bold text-emerald-700">
      {{ successMessage }}
    </div>

    <div class="grid gap-5 xl:grid-cols-12">
      <!-- Kolom Kiri: Pohon Hierarki Kategori & Indikator -->
      <section class="gov-card p-4.5 xl:col-span-5">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-[#DCE4EE] pb-3">
          <div class="flex items-center gap-2">
            <FolderTree class="h-4 w-4 text-[#0E5A8A]" />
            <h2 class="text-sm font-extrabold text-[#0B1F3A]">Struktur Hierarki Legenda</h2>
          </div>
          <div class="flex gap-1.5">
            <button
              type="button"
              class="gov-btn-secondary px-2.5 py-1 text-[11px]"
              @click="resetCategoryForm"
            >
              <FolderPlus class="h-3.5 w-3.5" />
              <span>Kategori</span>
            </button>
            <button
              type="button"
              class="gov-btn-primary px-2.5 py-1 text-[11px]"
              @click="resetLayerForm"
            >
              <Plus class="h-3.5 w-3.5" />
              <span>Indikator</span>
            </button>
          </div>
        </div>

        <div v-if="loading" class="py-8 text-center text-xs text-slate-400">
          Memuat struktur hierarki...
        </div>

        <div v-else class="max-h-[68vh] space-y-2.5 overflow-y-auto pr-1">
          <div
            v-for="{ node, depth } in flatTreeRows"
            :key="node.id"
            :style="{ marginLeft: `${depth * 14}px` }"
            class="rounded-xl border border-[#DCE4EE] bg-[#F8FAFC] p-3"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="min-w-0">
                <div class="truncate text-xs font-extrabold text-[#0B1F3A]">
                  {{ depth > 0 ? '↳ ' : '' }}{{ node.nama }}
                </div>
                <div class="font-mono-tabular truncate text-[10px] text-slate-500">
                  {{ node.slug }} · {{ node.layers.length }} indikator
                </div>
              </div>
              <div class="flex shrink-0 items-center gap-1">
                <button
                  type="button"
                  title="Edit kategori"
                  class="rounded-lg p-1.5 text-slate-500 transition hover:bg-white hover:text-[#0E5A8A]"
                  @click="editCategory(node)"
                >
                  <Pencil class="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  title="Hapus kategori"
                  class="rounded-lg p-1.5 text-slate-500 transition hover:bg-white hover:text-red-600"
                  @click="removeCategory(node)"
                >
                  <Trash2 class="h-3.5 w-3.5" />
                </button>
              </div>
            </div>

            <div v-if="node.layers.length > 0" class="mt-2 space-y-1">
              <div
                v-for="l in node.layers"
                :key="l.id"
                :class="[
                  'flex items-center justify-between rounded-lg border px-2.5 py-2 text-xs transition',
                  layerForm.id === l.id
                    ? 'border-[#0E5A8A] bg-[#F0F7FC] shadow-2xs'
                    : 'border-[#DCE4EE] bg-white',
                ]"
              >
                <div class="flex min-w-0 items-center gap-2">
                  <span
                    class="h-2.5 w-2.5 shrink-0 rounded-full"
                    :style="{ backgroundColor: l.color_hex }"
                  />
                  <div class="min-w-0">
                    <div class="truncate font-bold text-[#0B1F3A]">{{ l.nama }}</div>
                    <div class="flex items-center gap-1.5 text-[10px] text-slate-500">
                      <span class="rounded border border-[#DCE4EE] bg-[#F8FAFC] px-1.5 py-0.5 font-semibold">
                        {{ geometryTypeLabel(l.geometry_type) }}
                      </span>
                      <span v-if="!l.is_active" class="font-bold text-red-600">Nonaktif</span>
                    </div>
                  </div>
                </div>
                <div class="flex shrink-0 items-center gap-1">
                  <button
                    type="button"
                    class="rounded-lg p-1 text-slate-500 hover:bg-[#F4F7FA] hover:text-[#0E5A8A]"
                    @click="editLayer(l)"
                  >
                    <Pencil class="h-3.5 w-3.5" />
                  </button>
                  <button
                    type="button"
                    class="rounded-lg p-1 text-slate-500 hover:bg-red-50 hover:text-red-600"
                    @click="removeLayer(l)"
                  >
                    <Trash2 class="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Kolom Kanan: Form Editor Kategori / Indikator Kustom -->
      <section class="gov-card p-5 xl:col-span-7">
        <div class="mb-4 flex gap-2 border-b border-[#DCE4EE] pb-3">
          <button
            type="button"
            :class="activeTab === 'layer' ? 'gov-btn-primary' : 'gov-btn-secondary'"
            @click="activeTab = 'layer'"
          >
            {{ layerForm.id ? 'Edit Indikator Kustom' : 'Buat Indikator Kustom' }}
          </button>
          <button
            type="button"
            :class="activeTab === 'category' ? 'gov-btn-navy' : 'gov-btn-secondary'"
            @click="activeTab = 'category'"
          >
            {{ categoryForm.id ? 'Edit Kategori' : 'Tambah Kategori / Sub-Kategori' }}
          </button>
        </div>

        <!-- Form Kategori -->
        <form v-if="activeTab === 'category'" class="space-y-4 text-xs" @submit.prevent="saveCategory">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Induk Kategori (Hierarki)</label>
              <select v-model="categoryForm.parent_id" class="gov-select">
                <option :value="null">— Kategori Utama (Level 1) —</option>
                <option v-for="c in parentCategoryOptions" :key="c.id" :value="c.id">
                  {{ c.parent_id ? '↳ ' : '' }}{{ c.nama }}
                </option>
              </select>
            </div>
            <div>
              <label class="gov-label">Urutan Tampil</label>
              <input v-model.number="categoryForm.sort_order" type="number" class="gov-input tabular-nums" />
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Nama Kategori *</label>
              <input
                v-model="categoryForm.nama"
                type="text"
                required
                placeholder="Misal: Ekosistem Pesisir & Mangrove"
                class="gov-input"
              />
            </div>
            <div>
              <label class="gov-label">Slug (Opsional)</label>
              <input
                v-model="categoryForm.slug"
                type="text"
                placeholder="otomatis-dari-nama"
                class="gov-input font-mono-tabular"
              />
            </div>
          </div>

          <div>
            <label class="gov-label">Deskripsi Singkat</label>
            <textarea
              v-model="categoryForm.description"
              rows="2"
              placeholder="Penjelasan grup indikator pada legenda peta..."
              class="gov-textarea"
            />
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <button type="button" class="gov-btn-secondary" @click="resetCategoryForm">
              Reset
            </button>
            <button type="submit" :disabled="saving" class="gov-btn-navy">
              {{ saving ? 'Menyimpan...' : categoryForm.id ? 'Simpan Perubahan' : 'Buat Kategori' }}
            </button>
          </div>
        </form>

        <!-- Form Indikator Kustom -->
        <form v-else class="space-y-4 text-xs" @submit.prevent="saveLayer">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Kategori / Sub-Kategori *</label>
              <select v-model.number="layerForm.category_id" required class="gov-select">
                <option v-for="c in categories" :key="c.id" :value="c.id">
                  {{ c.parent_id ? '↳ ' : '' }}{{ c.nama }}
                </option>
              </select>
            </div>
            <div>
              <label class="gov-label">Nama Indikator *</label>
              <input
                v-model="layerForm.nama"
                type="text"
                required
                placeholder="Misal: Tutupan Mangrove Pesisir"
                class="gov-input"
              />
            </div>
          </div>

          <!-- Pilih Jenis Geometri -->
          <div>
            <label class="gov-label">Jenis Titik / Geometri di Peta *</label>
            <div class="grid gap-2 sm:grid-cols-2">
              <button
                v-for="card in geometryCards"
                :key="card.value"
                type="button"
                :class="[
                  'flex items-start gap-2.5 rounded-xl border p-3 text-left transition',
                  layerForm.geometry_type === card.value
                    ? 'border-[#0E5A8A] bg-[#F0F7FC] ring-1 ring-[#0E5A8A]'
                    : 'border-[#DCE4EE] bg-white hover:bg-[#F8FAFC]',
                ]"
                @click="layerForm.geometry_type = card.value"
              >
                <component
                  :is="card.icon"
                  :class="[
                    'mt-0.5 h-4 w-4 shrink-0',
                    layerForm.geometry_type === card.value ? 'text-[#0E5A8A]' : 'text-slate-400',
                  ]"
                />
                <div>
                  <div class="font-extrabold text-[#0B1F3A]">{{ card.label }}</div>
                  <div class="mt-0.5 text-[10px] leading-snug text-slate-500">{{ card.hint }}</div>
                </div>
              </button>
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-3">
            <div class="sm:col-span-2">
              <label class="gov-label">Warna Lapisan</label>
              <div class="flex flex-wrap items-center gap-1.5">
                <input
                  v-model="layerForm.color_hex"
                  type="color"
                  class="h-8 w-10 cursor-pointer rounded-lg border border-slate-300 bg-white p-0.5"
                />
                <button
                  v-for="c in colorPresets"
                  :key="c"
                  type="button"
                  class="h-6 w-6 rounded-full border-2 border-white shadow-xs transition hover:scale-110"
                  :style="{ backgroundColor: c, outline: layerForm.color_hex === c ? '2px solid #0B1F3A' : 'none' }"
                  @click="layerForm.color_hex = c"
                />
              </div>
            </div>
            <div>
              <label class="gov-label">Urutan Tampil</label>
              <input v-model.number="layerForm.sort_order" type="number" class="gov-input tabular-nums" />
            </div>
          </div>

          <div>
            <label class="gov-label">Deskripsi Indikator</label>
            <textarea
              v-model="layerForm.description"
              rows="2"
              placeholder="Penjelasan indikator dan kegunaannya bagi petugas maupun publik..."
              class="gov-textarea"
            />
          </div>

          <!-- Template Atribut Kustom -->
          <div class="rounded-xl border border-[#DCE4EE] bg-[#F8FAFC] p-3.5">
            <div class="mb-2 flex items-center justify-between">
              <div>
                <div class="font-extrabold text-[#0B1F3A]">Kolom Atribut Kustom Fitur</div>
                <div class="text-[10px] text-slate-500">
                  Otomatis muncul sebagai field form saat petugas menggambar fitur di Studio Peta.
                </div>
              </div>
              <button
                type="button"
                class="gov-btn-secondary px-2.5 py-1 text-[11px] text-[#0E5A8A]"
                @click="addAttributeTemplate"
              >
                <Plus class="h-3 w-3" />
                <span>Tambah Kolom</span>
              </button>
            </div>

            <div v-if="layerForm.default_attributes.length === 0" class="text-[11px] text-slate-400">
              Belum ada kolom atribut kustom. Klik "+ Tambah Kolom" bila ingin menambah kolom khusus (misal: Kerapatan, Lebar, Kondisi).
            </div>

            <div v-else class="space-y-2">
              <div
                v-for="(attr, idx) in layerForm.default_attributes"
                :key="idx"
                class="grid grid-cols-2 gap-2 rounded-lg border border-[#DCE4EE] bg-white p-2 sm:grid-cols-12 sm:border-0 sm:bg-transparent sm:p-0"
              >
                <input
                  v-model="attr.label"
                  type="text"
                  placeholder="Label (mis. Lebar Jalan)"
                  class="gov-input col-span-2 sm:col-span-4"
                />
                <input
                  v-model="attr.key"
                  type="text"
                  placeholder="key_field (lebar_m)"
                  class="gov-input font-mono-tabular col-span-2 sm:col-span-3"
                />
                <input
                  v-model="attr.unit"
                  type="text"
                  placeholder="Satuan (m/ha)"
                  class="gov-input col-span-1 sm:col-span-2"
                />
                <select v-model="attr.type" class="gov-select col-span-1 sm:col-span-2">
                  <option value="text">Teks</option>
                  <option value="number">Angka</option>
                </select>
                <button
                  type="button"
                  class="gov-btn-danger col-span-2 px-0 sm:col-span-1"
                  @click="removeAttributeTemplate(idx)"
                >
                  <Trash2 class="h-3.5 w-3.5" />
                  <span class="sm:hidden">Hapus Kolom</span>
                </button>
              </div>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-5 pt-1">
            <label class="flex cursor-pointer items-center gap-2 font-bold text-slate-700">
              <input v-model="layerForm.default_visible" type="checkbox" class="rounded border-slate-300 text-[#0E5A8A] accent-[#0E5A8A]" />
              <span>Tampil Otomatis saat Peta Dibuka</span>
            </label>
            <label class="flex cursor-pointer items-center gap-2 font-bold text-slate-700">
              <input v-model="layerForm.is_active" type="checkbox" class="rounded border-slate-300 text-[#0E5A8A] accent-[#0E5A8A]" />
              <span>Indikator Aktif</span>
            </label>
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <button type="button" class="gov-btn-secondary" @click="resetLayerForm">
              Reset
            </button>
            <button type="submit" :disabled="saving" class="gov-btn-primary">
              {{ saving ? 'Menyimpan...' : layerForm.id ? 'Simpan Perubahan' : 'Buat Indikator' }}
            </button>
          </div>
        </form>
      </section>
    </div>
  </div>
</template>
