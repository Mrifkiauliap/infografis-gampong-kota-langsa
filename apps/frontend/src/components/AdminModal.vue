<script setup lang="ts">
import {
  CheckCircle2,
  ClipboardEdit,
  MapPin,
  Plus,
  Save,
  Shield,
  Trash2,
  Upload,
  Users,
  X,
} from 'lucide-vue-next'
import { computed, reactive, ref, watch } from 'vue'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'
import type {
  IndicatorItem,
  PermissionGroup,
  RoleSummary,
  SDGParameterItem,
  UserAccount,
} from '@/types/api'
import { NAMA_BULAN } from '@/utils/format'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const auth = useAuthStore()
const store = useDashboardStore()

const canWriteGampong = computed(() => auth.hasPermission('gampong:write'))
const canWriteFeatures = computed(() => auth.hasPermission('features:write'))
const canManageUsers = computed(() => auth.hasPermission('users:manage'))
const canManageRoles = computed(() => auth.hasPermission('roles:manage'))

type AdminTab = 'profil' | 'sdgs' | 'titik' | 'rbac'
const activeTab = ref<AdminTab>('profil')
const notice = ref('')
const errNotice = ref('')
const saving = ref(false)

// === Tab 1: Profil, Statistik & Indikator ===
const periodYear = ref(store.selectedYear)
const periodMonth = ref(store.selectedMonth)

const profileForm = reactive({
  nama: '',
  kategori: '',
  deskripsi: '',
  isEvacuationHub: false,
  status: 'active' as 'active' | 'draft',
  luasWilayahKm2: null as number | null,
  jumlahPenduduk: null as number | null,
  kepalaKeluarga: null as number | null,
  garisPantaiKm: null as number | null,
  ekosistemMangroveHa: null as number | null,
  sumberData: '',
})
const indicatorsForm = ref<IndicatorItem[]>([])
const uploadTitle = ref('')
const uploadFile = ref<File | null>(null)

// === Tab 2: Parameter Manual SDGs ===
interface EditableSDG {
  code: string
  title: string
  color_hex: string
  score: number
  score_source: 'calculated' | 'manual'
  notes: string
  parameters: SDGParameterItem[]
}

const DEFAULT_SDG_GOALS = [
  { code: 'SDG-01', title: 'Desa Tanpa Kemiskinan', color_hex: '#E5243B' },
  { code: 'SDG-02', title: 'Desa Tanpa Kelaparan', color_hex: '#DDA63A' },
  { code: 'SDG-03', title: 'Desa Sehat dan Sejahtera', color_hex: '#4C9F38' },
  { code: 'SDG-06', title: 'Desa Layak Air Bersih & Sanitasi', color_hex: '#26BDE2' },
  { code: 'SDG-08', title: 'Pertumbuhan Ekonomi Desa Merata', color_hex: '#A21942' },
  { code: 'SDG-14', title: 'Desa Peduli Lingkungan Laut & Pesisir', color_hex: '#0A97D9' },
]

const sdgForms = ref<EditableSDG[]>([])

// === Tab 3: Titik Infografis & Kedalaman ===
const featureLayerSlug = ref('risiko-banjir')
const featureList = ref<
  Array<{
    id: number
    nama: string
    geometry_type: string
    properties: Record<string, unknown>
  }>
>([])
const pointForm = reactive({
  nama: '',
  layerSlug: 'risiko-banjir',
  domain: 'kebencanaan',
  lat: 4.4648,
  lng: 97.9635,
  kedalamanCm: 35 as number | null,
  levelBahaya: 'Sedang',
  status: 'Waspada Genangan',
  deskripsi: '',
  rekomendasi: '',
  recordedAt: new Date().toISOString().slice(0, 10),
})

// === Tab 4: User & RBAC ===
const usersList = ref<UserAccount[]>([])
const rolesList = ref<RoleSummary[]>([])
const permGroups = ref<PermissionGroup[]>([])
const userForm = reactive({
  name: '',
  email: '',
  password: '',
  roleId: 0,
})
const roleForm = reactive({
  id: 0,
  name: '',
  description: '',
  permissionCodes: [] as string[],
})

function syncFormsFromActive() {
  const g = store.activeGampong
  if (!g) return
  periodYear.value = g.tahun || store.selectedYear
  periodMonth.value = g.bulan ?? store.selectedMonth

  profileForm.nama = g.nama
  profileForm.kategori = g.kategori
  profileForm.deskripsi = g.deskripsi
  profileForm.isEvacuationHub = g.is_evacuation_hub
  profileForm.status = g.status
  profileForm.luasWilayahKm2 = g.statistics?.luas_wilayah_km2 ?? null
  profileForm.jumlahPenduduk = g.statistics?.jumlah_penduduk ?? null
  profileForm.kepalaKeluarga = g.statistics?.kepala_keluarga ?? null
  profileForm.garisPantaiKm = g.statistics?.garis_pantai_km ?? null
  profileForm.ekosistemMangroveHa = g.statistics?.ekosistem_mangrove_ha ?? null
  profileForm.sumberData = g.statistics?.sumber_data ?? 'Survei Lapangan PKM 2026'

  indicatorsForm.value = g.key_indicators.map((it) => ({ ...it }))

  const byCode = new Map(g.sdg_scores.map((s) => [s.code, s]))
  sdgForms.value = DEFAULT_SDG_GOALS.map((goal) => {
    const existing = byCode.get(goal.code)
    return {
      code: goal.code,
      title: existing?.title || goal.title,
      color_hex: existing?.color_hex || goal.color_hex,
      score: existing?.score ?? 70,
      score_source: existing?.score_source ?? 'manual',
      notes: existing?.notes ?? '',
      parameters: existing?.parameters?.map((p) => ({ ...p })) ?? [],
    }
  })

  pointForm.lat = g.center?.lat ?? 4.4648
  pointForm.lng = g.center?.lng ?? 97.9635
}

function showSuccess(msg: string) {
  notice.value = msg
  errNotice.value = ''
  window.setTimeout(() => {
    notice.value = ''
  }, 4000)
}

function showError(err: unknown, fallback: string) {
  errNotice.value = err instanceof Error ? err.message : fallback
  notice.value = ''
}

async function loadTabPeriodData() {
  if (!store.activeSlug) return
  await store.selectGampong(store.activeSlug, periodYear.value, periodMonth.value)
  syncFormsFromActive()
}

async function saveProfileAndStats() {
  const g = store.activeGampong
  if (!g) return
  saving.value = true
  try {
    await api.updateGampong(g.id, {
      kecamatan_id: g.kecamatan.id,
      kode_gampong: g.kode_gampong,
      slug: g.slug,
      nama: profileForm.nama.trim(),
      kategori: profileForm.kategori.trim(),
      deskripsi: profileForm.deskripsi.trim(),
      center_lat: g.center?.lat ?? null,
      center_lng: g.center?.lng ?? null,
      is_evacuation_hub: profileForm.isEvacuationHub,
      status: profileForm.status,
    })

    await api.upsertStatistics(g.id, {
      tahun: periodYear.value,
      bulan: periodMonth.value,
      luas_wilayah_km2: profileForm.luasWilayahKm2,
      jumlah_penduduk: profileForm.jumlahPenduduk,
      kepala_keluarga: profileForm.kepalaKeluarga,
      garis_pantai_km: profileForm.garisPantaiKm,
      ekosistem_mangrove_ha: profileForm.ekosistemMangroveHa,
      sumber_data: profileForm.sumberData.trim(),
    })

    await api.replaceIndicators(g.id, {
      tahun: periodYear.value,
      bulan: periodMonth.value,
      indicators: indicatorsForm.value.filter((i) => i.code.trim() && i.label.trim()),
    })

    await Promise.all([store.refreshBoundaries(), store.refreshActiveGampong()])
    showSuccess('Profil, statistik, & indikator periode ini berhasil disimpan.')
  } catch (err) {
    showError(err, 'Gagal menyimpan profil gampong')
  } finally {
    saving.value = false
  }
}

function addIndicatorRow() {
  const idx = indicatorsForm.value.length + 1
  indicatorsForm.value.push({
    code: `indikator_${idx}`,
    label: 'Indikator Baru',
    value: 70,
    unit: '%',
    color_key: 'blue',
  })
}

async function handleUploadFoto() {
  const g = store.activeGampong
  if (!g || !uploadFile.value) return
  saving.value = true
  try {
    await api.uploadMedia(g.id, uploadFile.value, uploadTitle.value || g.nama, '', false)
    uploadTitle.value = ''
    uploadFile.value = null
    await store.refreshActiveGampong()
    showSuccess('Foto berhasil diunggah ke penyimpanan aman.')
  } catch (err) {
    showError(err, 'Gagal mengunggah foto')
  } finally {
    saving.value = false
  }
}

async function handleDeleteFoto(mediaId: number) {
  await api.deleteMedia(mediaId)
  await store.refreshActiveGampong()
  showSuccess('Foto dihapus.')
}

function addSdgParameter(sdg: EditableSDG) {
  sdg.parameters.push({
    param_name: '',
    param_value: 0,
    target_value: 100,
    unit: 'KK',
    notes: '',
  })
}

function computePreviewScore(sdg: EditableSDG): number {
  const valid = sdg.parameters.filter((p) => p.target_value && p.target_value > 0)
  if (valid.length === 0) return sdg.score
  const sum = valid.reduce((acc, p) => {
    const pct = Math.max(0, Math.min(100, (p.param_value / (p.target_value || 1)) * 100))
    return acc + pct
  }, 0)
  return Math.round((sum / valid.length) * 100) / 100
}

async function saveSDGs() {
  const g = store.activeGampong
  if (!g) return
  saving.value = true
  try {
    await api.upsertSDGs(g.id, {
      tahun: periodYear.value,
      bulan: periodMonth.value,
      scores: sdgForms.value.map((s) => ({
        code: s.code,
        score: s.score_source === 'calculated' ? computePreviewScore(s) : s.score,
        score_source: s.score_source,
        notes: s.notes,
        parameters: s.parameters.filter((p) => p.param_name.trim() !== ''),
      })),
    })
    await store.selectGampong(g.slug, periodYear.value, periodMonth.value)
    syncFormsFromActive()
    showSuccess('Rekap SDGs & parameter manual bulanan berhasil disimpan.')
  } catch (err) {
    showError(err, 'Gagal menyimpan data SDGs')
  } finally {
    saving.value = false
  }
}

async function loadLayerFeaturesList() {
  const layer = store.allLayers.find((l) => l.slug === featureLayerSlug.value)
  if (!layer) return
  featureList.value = await api.listLayerFeaturesAdmin(layer.id)
}

async function createPointFeature() {
  const layer = store.allLayers.find((l) => l.slug === pointForm.layerSlug)
  if (!layer || !pointForm.nama.trim()) return
  saving.value = true
  try {
    await api.createFeature({
      layer_id: layer.id,
      gampong_id: store.activeGampong?.id ?? null,
      nama: pointForm.nama.trim(),
      deskripsi: pointForm.deskripsi.trim(),
      geometry: {
        type: 'Point',
        coordinates: [pointForm.lng, pointForm.lat],
      },
      properties: {
        domain: pointForm.domain,
        status: pointForm.status.trim(),
        level_bahaya: pointForm.levelBahaya,
        kedalaman_cm: pointForm.kedalamanCm,
        rekomendasi: pointForm.rekomendasi.trim(),
        parameter: [
          {
            label: 'Identifikasi Kedalaman',
            nilai: pointForm.kedalamanCm !== null ? `${pointForm.kedalamanCm} cm` : '—',
          },
          { label: 'Level Bahaya', nilai: pointForm.levelBahaya },
        ],
      },
      recorded_at: pointForm.recordedAt,
    })
    pointForm.nama = ''
    pointForm.deskripsi = ''
    pointForm.rekomendasi = ''
    await Promise.all([store.reloadLayer(pointForm.layerSlug), loadLayerFeaturesList()])
    showSuccess('Titik infografis berhasil ditambahkan ke peta.')
  } catch (err) {
    showError(err, 'Gagal menambah titik peta')
  } finally {
    saving.value = false
  }
}

async function deleteFeatureItem(id: number) {
  if (!window.confirm('Hapus fitur peta ini?')) return
  await api.deleteFeature(id)
  await Promise.all([store.reloadLayer(featureLayerSlug.value), loadLayerFeaturesList()])
  showSuccess('Fitur peta berhasil dihapus.')
}

async function loadRbacData() {
  if (canManageUsers.value) {
    usersList.value = await api.listUsers()
  }
  if (canManageUsers.value || canManageRoles.value) {
    rolesList.value = await api.listRoles()
    if (!userForm.roleId && rolesList.value[0]) {
      userForm.roleId = rolesList.value[0].id
    }
  }
  if (canManageRoles.value) {
    permGroups.value = await api.listPermissions()
  }
}

async function handleCreateUser() {
  saving.value = true
  try {
    await api.createUser({
      name: userForm.name.trim(),
      email: userForm.email.trim(),
      password: userForm.password,
      role_id: userForm.roleId,
    })
    userForm.name = ''
    userForm.email = ''
    userForm.password = ''
    await loadRbacData()
    showSuccess('Akun pengguna baru berhasil dibuat.')
  } catch (err) {
    showError(err, 'Gagal membuat pengguna')
  } finally {
    saving.value = false
  }
}

async function selectRoleForEdit(id: number) {
  const detail = await api.getRole(id)
  roleForm.id = detail.id
  roleForm.name = detail.name
  roleForm.description = detail.description || ''
  roleForm.permissionCodes = [...(detail.permission_codes || [])]
}

async function saveRole() {
  saving.value = true
  try {
    if (roleForm.id > 0) {
      await api.updateRole(roleForm.id, {
        name: roleForm.name.trim(),
        description: roleForm.description.trim(),
        permission_codes: roleForm.permissionCodes,
      })
    } else {
      await api.createRole({
        name: roleForm.name.trim(),
        description: roleForm.description.trim(),
        permission_codes: roleForm.permissionCodes,
      })
    }
    roleForm.id = 0
    roleForm.name = ''
    roleForm.description = ''
    roleForm.permissionCodes = []
    await loadRbacData()
    showSuccess('Peran dan daftar hak akses berhasil diperbarui.')
  } catch (err) {
    showError(err, 'Gagal menyimpan role')
  } finally {
    saving.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    syncFormsFromActive()
    if (canWriteGampong.value) activeTab.value = 'profil'
    else if (canWriteFeatures.value) activeTab.value = 'titik'
    else activeTab.value = 'rbac'
  },
)

watch(activeTab, (tab) => {
  if (tab === 'titik' && canWriteFeatures.value) {
    void loadLayerFeaturesList()
  } else if (tab === 'rbac') {
    void loadRbacData()
  }
})
</script>

<template>
  <div
    v-if="props.open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4 backdrop-blur-xs"
  >
    <div
      class="flex max-h-[92vh] w-full max-w-5xl flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl"
    >
      <!-- Header Modal -->
      <div class="flex items-center justify-between border-b border-slate-200 bg-slate-900 px-5 py-4 text-white">
        <div>
          <h3 class="text-base font-extrabold">Panel Kelola Data &amp; Administrasi</h3>
          <p class="text-xs text-sky-300">
            Gampong Aktif: {{ store.activeGampong?.nama || '—' }} · Hak akses mengikuti izin RBAC akun
          </p>
        </div>
        <button
          type="button"
          class="rounded-lg p-1 text-slate-300 hover:bg-slate-800 hover:text-white"
          @click="emit('close')"
        >
          <X class="h-5 w-5" />
        </button>
      </div>

      <!-- Tabs Navigasi -->
      <div class="flex flex-wrap gap-1 border-b border-slate-200 bg-slate-50 px-5 pt-2.5 text-xs font-bold">
        <button
          v-if="canWriteGampong"
          type="button"
          :class="[
            'rounded-t-lg px-4 py-2 transition',
            activeTab === 'profil'
              ? 'border border-b-0 border-slate-200 bg-white text-sky-700'
              : 'text-slate-600 hover:text-slate-900',
          ]"
          @click="activeTab = 'profil'"
        >
          1. Profil, Statistik &amp; Foto
        </button>
        <button
          v-if="canWriteGampong"
          type="button"
          :class="[
            'inline-flex items-center gap-1.5 rounded-t-lg px-4 py-2 transition',
            activeTab === 'sdgs'
              ? 'border border-b-0 border-slate-200 bg-white text-sky-700'
              : 'text-slate-600 hover:text-slate-900',
          ]"
          @click="activeTab = 'sdgs'"
        >
          <ClipboardEdit class="h-3.5 w-3.5" />
          2. Form Parameter Manual SDGs (Bulanan)
        </button>
        <button
          v-if="canWriteFeatures"
          type="button"
          :class="[
            'inline-flex items-center gap-1.5 rounded-t-lg px-4 py-2 transition',
            activeTab === 'titik'
              ? 'border border-b-0 border-slate-200 bg-white text-sky-700'
              : 'text-slate-600 hover:text-slate-900',
          ]"
          @click="activeTab = 'titik'"
        >
          <MapPin class="h-3.5 w-3.5" />
          3. Titik Kedalaman &amp; Kotak Abrasi
        </button>
        <button
          v-if="canManageUsers || canManageRoles"
          type="button"
          :class="[
            'inline-flex items-center gap-1.5 rounded-t-lg px-4 py-2 transition',
            activeTab === 'rbac'
              ? 'border border-b-0 border-slate-200 bg-white text-sky-700'
              : 'text-slate-600 hover:text-slate-900',
          ]"
          @click="activeTab = 'rbac'"
        >
          <Shield class="h-3.5 w-3.5" />
          4. Pengguna &amp; RBAC
        </button>
      </div>

      <!-- Notifikasi -->
      <div v-if="notice" class="flex items-center gap-2 bg-emerald-50 px-5 py-2 text-xs font-bold text-emerald-800">
        <CheckCircle2 class="h-4 w-4" />
        <span>{{ notice }}</span>
      </div>
      <div v-if="errNotice" class="bg-red-50 px-5 py-2 text-xs font-bold text-red-700">
        {{ errNotice }}
      </div>

      <!-- Konten Tab -->
      <div class="flex-1 space-y-5 overflow-y-auto p-5 text-xs">
        <!-- TAB 1: PROFIL & STATISTIK BULANAN -->
        <div v-if="activeTab === 'profil'" class="space-y-5">
          <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-sky-200 bg-sky-50/70 p-3">
            <div class="font-bold text-sky-900">Pilih Periode Rekap Bulanan Data:</div>
            <div class="flex items-center gap-2">
              <select v-model.number="periodMonth" class="rounded-lg border border-sky-300 bg-white px-2.5 py-1.5 font-semibold" @change="loadTabPeriodData">
                <option v-for="(label, idx) in NAMA_BULAN" :key="idx" :value="idx">{{ label }}</option>
              </select>
              <input v-model.number="periodYear" type="number" min="2020" max="2035" class="w-24 rounded-lg border border-sky-300 bg-white px-2.5 py-1.5 font-semibold" @change="loadTabPeriodData" />
            </div>
          </div>

          <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
            <div>
              <label class="mb-1 block font-bold text-slate-700">Nama Gampong</label>
              <input v-model="profileForm.nama" type="text" class="w-full rounded-lg border border-slate-300 px-3 py-2 font-semibold" />
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-700">Kategori Karakteristik</label>
              <input v-model="profileForm.kategori" type="text" class="w-full rounded-lg border border-slate-300 px-3 py-2" />
            </div>
          </div>

          <div>
            <label class="mb-1 block font-bold text-slate-700">Deskripsi Profil</label>
            <textarea v-model="profileForm.deskripsi" rows="2" class="w-full rounded-lg border border-slate-300 p-2.5" />
          </div>

          <label class="inline-flex items-center gap-2 font-bold text-teal-800">
            <input v-model="profileForm.isEvacuationHub" type="checkbox" class="h-4 w-4 rounded border-slate-300 text-teal-600" />
            Tetapkan sebagai Titik Kumpul Evakuasi Utama
          </label>

          <div class="grid grid-cols-2 gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 md:grid-cols-3">
            <div>
              <label class="mb-1 block font-bold text-slate-600">Luas Wilayah (km²)</label>
              <input v-model.number="profileForm.luasWilayahKm2" type="number" step="0.01" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5" />
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-600">Jumlah Penduduk</label>
              <input v-model.number="profileForm.jumlahPenduduk" type="number" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5" />
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-600">Kepala Keluarga</label>
              <input v-model.number="profileForm.kepalaKeluarga" type="number" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5" />
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-600">Garis Pantai (km)</label>
              <input v-model.number="profileForm.garisPantaiKm" type="number" step="0.01" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5" />
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-600">Mangrove &amp; RTH (ha)</label>
              <input v-model.number="profileForm.ekosistemMangroveHa" type="number" step="0.01" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5" />
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-600">Sumber Data</label>
              <input v-model="profileForm.sumberData" type="text" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5" />
            </div>
          </div>

          <!-- Indikator Kunci -->
          <div class="space-y-2 rounded-xl border border-slate-200 bg-slate-50 p-4">
            <div class="flex items-center justify-between">
              <h4 class="font-extrabold text-slate-800">Indikator Kunci Lapangan</h4>
              <button type="button" class="inline-flex items-center gap-1 font-bold text-sky-700 hover:underline" @click="addIndicatorRow">
                <Plus class="h-3.5 w-3.5" /> Tambah Indikator
              </button>
            </div>
            <div v-for="(ind, idx) in indicatorsForm" :key="idx" class="grid grid-cols-12 gap-2">
              <input v-model="ind.label" placeholder="Nama indikator" class="col-span-5 rounded-lg border border-slate-300 bg-white px-2 py-1.5" />
              <input v-model.number="ind.value" type="number" step="0.1" class="col-span-2 rounded-lg border border-slate-300 bg-white px-2 py-1.5" />
              <input v-model="ind.unit" placeholder="%" class="col-span-2 rounded-lg border border-slate-300 bg-white px-2 py-1.5" />
              <select v-model="ind.color_key" class="col-span-2 rounded-lg border border-slate-300 bg-white px-1.5 py-1.5">
                <option value="blue">Biru</option>
                <option value="green">Hijau</option>
                <option value="amber">Kuning</option>
                <option value="red">Merah</option>
              </select>
              <button type="button" class="col-span-1 flex items-center justify-center text-red-600 hover:bg-red-50 rounded-lg" @click="indicatorsForm.splice(idx, 1)">
                <Trash2 class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>

          <div class="flex justify-end">
            <button
              type="button"
              :disabled="saving"
              class="inline-flex items-center gap-1.5 rounded-xl bg-sky-700 px-5 py-2.5 font-bold text-white shadow hover:bg-sky-800 disabled:opacity-50"
              @click="saveProfileAndStats"
            >
              <Save class="h-4 w-4" />
              <span>{{ saving ? 'Menyimpan...' : 'Simpan Profil & Statistik Periode Ini' }}</span>
            </button>
          </div>

          <!-- Upload Foto Galeri -->
          <div class="space-y-3 rounded-xl border border-slate-200 bg-white p-4">
            <h4 class="font-extrabold text-slate-800">Unggah Foto Dokumentasi Gampong</h4>
            <div class="flex flex-wrap items-center gap-2">
              <input v-model="uploadTitle" type="text" placeholder="Judul foto" class="rounded-lg border border-slate-300 px-3 py-1.5" />
              <input
                type="file"
                accept="image/*"
                class="text-xs"
                @change="(e) => { uploadFile = (e.target as HTMLInputElement).files?.[0] || null }"
              />
              <button
                type="button"
                :disabled="!uploadFile || saving"
                class="inline-flex items-center gap-1 rounded-lg bg-emerald-600 px-3 py-1.5 font-bold text-white hover:bg-emerald-700 disabled:opacity-50"
                @click="handleUploadFoto"
              >
                <Upload class="h-3.5 w-3.5" /> Unggah
              </button>
            </div>
            <div v-if="store.activeGampong?.gallery.length" class="flex flex-wrap gap-2 pt-2">
              <div
                v-for="m in store.activeGampong.gallery"
                :key="m.id"
                class="flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1.5"
              >
                <span class="font-semibold">{{ m.title || `Foto #${m.id}` }}</span>
                <button type="button" class="text-red-600 hover:text-red-800" @click="handleDeleteFoto(m.id)">
                  <Trash2 class="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 2: FORM PARAMETER MANUAL SDGS BULANAN -->
        <div v-if="activeTab === 'sdgs'" class="space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-sky-200 bg-sky-50/70 p-3">
            <div>
              <div class="font-extrabold text-sky-950">Rekap Bulanan &amp; Input Parameter Manual SDGs</div>
              <div class="text-[11px] text-sky-700">
                Admin dapat menambahkan baris parameter manual lalu memilih apakah skor dihitung otomatis dari parameter atau diinput langsung.
              </div>
            </div>
            <div class="flex items-center gap-2">
              <select v-model.number="periodMonth" class="rounded-lg border border-sky-300 bg-white px-2.5 py-1.5 font-semibold" @change="loadTabPeriodData">
                <option v-for="(label, idx) in NAMA_BULAN" :key="idx" :value="idx">{{ label }}</option>
              </select>
              <input v-model.number="periodYear" type="number" min="2020" max="2035" class="w-24 rounded-lg border border-sky-300 bg-white px-2.5 py-1.5 font-semibold" @change="loadTabPeriodData" />
            </div>
          </div>

          <div
            v-for="sdg in sdgForms"
            :key="sdg.code"
            class="space-y-3 rounded-xl border border-slate-200 bg-slate-50/70 p-4"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2.5">
                <span
                  class="rounded-lg px-2 py-1 font-extrabold text-white"
                  :style="{ backgroundColor: sdg.color_hex }"
                >
                  {{ sdg.code }}
                </span>
                <span class="text-sm font-extrabold text-slate-900">{{ sdg.title }}</span>
              </div>

              <div class="flex items-center gap-2">
                <select v-model="sdg.score_source" class="rounded-lg border border-slate-300 bg-white px-2 py-1 font-semibold">
                  <option value="calculated">Hitung Otomatis dari Parameter</option>
                  <option value="manual">Input Skor Manual Langsung</option>
                </select>
                <input
                  v-if="sdg.score_source === 'manual'"
                  v-model.number="sdg.score"
                  type="number"
                  min="0"
                  max="100"
                  step="0.5"
                  class="w-20 rounded-lg border border-slate-300 bg-white px-2 py-1 font-mono font-bold"
                />
                <span v-else class="rounded-lg bg-sky-100 px-2.5 py-1 font-mono font-extrabold text-sky-900">
                  Skor: {{ computePreviewScore(sdg) }}
                </span>
              </div>
            </div>

            <input
              v-model="sdg.notes"
              type="text"
              placeholder="Catatan ringkas capaian SDGs pada bulan ini..."
              class="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5"
            />

            <div class="space-y-2 rounded-lg border border-slate-200 bg-white p-3">
              <div class="flex items-center justify-between">
                <span class="font-bold text-slate-700">Daftar Parameter Manual ({{ sdg.parameters.length }})</span>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 font-bold text-sky-700 hover:underline"
                  @click="addSdgParameter(sdg)"
                >
                  <Plus class="h-3.5 w-3.5" /> Tambah Parameter
                </button>
              </div>
              <div
                v-for="(p, idx) in sdg.parameters"
                :key="idx"
                class="grid grid-cols-12 items-center gap-2"
              >
                <input
                  v-model="p.param_name"
                  placeholder="Nama parameter"
                  class="col-span-4 rounded-lg border border-slate-300 px-2 py-1"
                />
                <input
                  v-model.number="p.param_value"
                  type="number"
                  step="0.01"
                  placeholder="Aktual"
                  class="col-span-2 rounded-lg border border-slate-300 px-2 py-1"
                />
                <input
                  v-model.number="p.target_value"
                  type="number"
                  step="0.01"
                  placeholder="Target"
                  class="col-span-2 rounded-lg border border-slate-300 px-2 py-1"
                />
                <input
                  v-model="p.unit"
                  placeholder="Satuan"
                  class="col-span-1 rounded-lg border border-slate-300 px-2 py-1"
                />
                <input
                  v-model="p.notes"
                  placeholder="Catatan"
                  class="col-span-2 rounded-lg border border-slate-300 px-2 py-1"
                />
                <button
                  type="button"
                  class="col-span-1 flex justify-center text-red-600 hover:text-red-800"
                  @click="sdg.parameters.splice(idx, 1)"
                >
                  <Trash2 class="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          </div>

          <div class="flex justify-end">
            <button
              type="button"
              :disabled="saving"
              class="inline-flex items-center gap-1.5 rounded-xl bg-sky-700 px-5 py-2.5 font-bold text-white shadow hover:bg-sky-800 disabled:opacity-50"
              @click="saveSDGs"
            >
              <Save class="h-4 w-4" />
              <span>{{ saving ? 'Menyimpan...' : 'Simpan Rekap SDGs Bulanan' }}</span>
            </button>
          </div>
        </div>

        <!-- TAB 3: TITIK KEDALAMAN & KOTAK ABRASI -->
        <div v-if="activeTab === 'titik'" class="space-y-4">
          <form class="space-y-3 rounded-xl border border-sky-200 bg-sky-50/70 p-4" @submit.prevent="createPointFeature">
            <h4 class="text-sm font-extrabold text-sky-950">
              Tambah Titik Infografis &amp; Identifikasi Kedalaman
            </h4>
            <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
              <div class="md:col-span-2">
                <label class="mb-1 block font-bold text-slate-700">Nama Titik Pantau *</label>
                <input v-model="pointForm.nama" required type="text" placeholder="Contoh: Titik Kedalaman Genangan Sungai Pauh" class="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5" />
              </div>
              <div>
                <label class="mb-1 block font-bold text-slate-700">Lapisan Peta</label>
                <select v-model="pointForm.layerSlug" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5">
                  <option value="risiko-banjir">Risiko Banjir</option>
                  <option value="risiko-rob">Risiko Rob/Pasang Air Laut</option>
                  <option value="titik-pantau-kualitas-air">Titik Pantau Kualitas Air</option>
                  <option value="infrastruktur">Infrastruktur</option>
                  <option value="titik-kumpul-evakuasi">Titik Kumpul &amp; Jalur Evakuasi</option>
                </select>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-3 md:grid-cols-5">
              <div>
                <label class="mb-1 block font-bold text-slate-700">Lintang</label>
                <input v-model.number="pointForm.lat" type="number" step="0.000001" required class="w-full rounded-lg border border-slate-300 bg-white px-2 py-1.5 font-mono" />
              </div>
              <div>
                <label class="mb-1 block font-bold text-slate-700">Bujur</label>
                <input v-model.number="pointForm.lng" type="number" step="0.000001" required class="w-full rounded-lg border border-slate-300 bg-white px-2 py-1.5 font-mono" />
              </div>
              <div>
                <label class="mb-1 block font-bold text-slate-700">Kedalaman (cm)</label>
                <input v-model.number="pointForm.kedalamanCm" type="number" step="0.5" min="0" class="w-full rounded-lg border border-slate-300 bg-white px-2 py-1.5" />
              </div>
              <div>
                <label class="mb-1 block font-bold text-slate-700">Level Bahaya</label>
                <select v-model="pointForm.levelBahaya" class="w-full rounded-lg border border-slate-300 bg-white px-2 py-1.5">
                  <option value="Rendah">Rendah</option>
                  <option value="Sedang">Sedang</option>
                  <option value="Tinggi">Tinggi</option>
                  <option value="Sangat Tinggi">Sangat Tinggi</option>
                </select>
              </div>
              <div>
                <label class="mb-1 block font-bold text-slate-700">Domain Riset</label>
                <select v-model="pointForm.domain" class="w-full rounded-lg border border-slate-300 bg-white px-2 py-1.5">
                  <option value="kebencanaan">Kebencanaan</option>
                  <option value="potensi-desa">Potensi Desa</option>
                  <option value="lingkungan-sda">Lingkungan &amp; SDA</option>
                  <option value="sisfor">Sisfor</option>
                  <option value="infrastruktur">Infrastruktur &amp; Tata Ruang</option>
                </select>
              </div>
            </div>

            <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
              <textarea v-model="pointForm.deskripsi" rows="2" placeholder="Hasil pengamatan lapangan..." class="w-full rounded-lg border border-slate-300 bg-white p-2" />
              <textarea v-model="pointForm.rekomendasi" rows="2" placeholder="Rekomendasi mitigasi..." class="w-full rounded-lg border border-slate-300 bg-white p-2" />
            </div>

            <div class="flex justify-end">
              <button type="submit" :disabled="saving" class="rounded-xl bg-sky-700 px-4 py-2 font-bold text-white hover:bg-sky-800">
                Tambah Titik ke Peta
              </button>
            </div>
          </form>

          <div class="space-y-2 rounded-xl border border-slate-200 bg-white p-4">
            <div class="flex items-center justify-between">
              <h4 class="font-extrabold text-slate-800">Daftar Fitur per Lapisan (Termasuk Kotak Abrasi)</h4>
              <select v-model="featureLayerSlug" class="rounded-lg border border-slate-300 px-2.5 py-1.5 font-semibold" @change="loadLayerFeaturesList">
                <option value="risiko-abrasi">Risiko Abrasi (Kotak Abrasi)</option>
                <option value="risiko-banjir">Risiko Banjir (Kedalaman)</option>
                <option value="risiko-rob">Risiko Rob</option>
                <option value="titik-pantau-kualitas-air">Kualitas Air</option>
                <option value="infrastruktur">Infrastruktur</option>
                <option value="titik-kumpul-evakuasi">Titik Kumpul &amp; Evakuasi</option>
              </select>
            </div>

            <div class="divide-y divide-slate-100">
              <div v-for="f in featureList" :key="f.id" class="flex items-center justify-between py-2">
                <div>
                  <div class="font-bold text-slate-800">{{ f.nama }}</div>
                  <div class="text-[11px] text-slate-500">
                    Tipe: {{ f.geometry_type }}
                    <span v-if="f.properties?.kedalaman_cm !== undefined"> · Kedalaman: {{ f.properties.kedalaman_cm }} cm</span>
                  </div>
                </div>
                <button type="button" class="rounded-lg p-1.5 text-red-600 hover:bg-red-50" @click="deleteFeatureItem(f.id)">
                  <Trash2 class="h-4 w-4" />
                </button>
              </div>
              <div v-if="featureList.length === 0" class="py-4 text-center text-slate-400">
                Belum ada fitur pada lapisan ini.
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 4: PENGGUNA & RBAC -->
        <div v-if="activeTab === 'rbac'" class="grid grid-cols-1 gap-4 lg:grid-cols-2">
          <!-- Manajemen User -->
          <div v-if="canManageUsers" class="space-y-3 rounded-xl border border-slate-200 bg-slate-50 p-4">
            <h4 class="flex items-center gap-1.5 text-sm font-extrabold text-slate-900">
              <Users class="h-4 w-4 text-sky-600" />
              Akun Pengguna ({{ usersList.length }})
            </h4>
            <form class="space-y-2 rounded-lg border border-slate-200 bg-white p-3" @submit.prevent="handleCreateUser">
              <div class="grid grid-cols-2 gap-2">
                <input v-model="userForm.name" required placeholder="Nama lengkap" class="rounded-lg border border-slate-300 px-2.5 py-1.5" />
                <input v-model="userForm.email" required type="email" placeholder="Email login" class="rounded-lg border border-slate-300 px-2.5 py-1.5" />
              </div>
              <div class="grid grid-cols-2 gap-2">
                <input v-model="userForm.password" required type="password" placeholder="Password awal" class="rounded-lg border border-slate-300 px-2.5 py-1.5" />
                <select v-model.number="userForm.roleId" class="rounded-lg border border-slate-300 px-2 py-1.5">
                  <option v-for="r in rolesList" :key="r.id" :value="r.id">{{ r.name }}</option>
                </select>
              </div>
              <button type="submit" class="w-full rounded-lg bg-sky-700 py-1.5 font-bold text-white hover:bg-sky-800">
                Tambah Akun Pengguna
              </button>
            </form>

            <div class="divide-y divide-slate-200 rounded-lg border border-slate-200 bg-white">
              <div v-for="u in usersList" :key="u.id" class="flex items-center justify-between px-3 py-2">
                <div>
                  <div class="font-bold text-slate-900">{{ u.name }}</div>
                  <div class="text-[11px] text-slate-500">{{ u.email }}</div>
                </div>
                <span class="rounded-full bg-sky-50 px-2.5 py-0.5 text-[10px] font-bold text-sky-800">
                  {{ u.role.name }}
                </span>
              </div>
            </div>
          </div>

          <!-- Manajemen Peran & Hak Akses Dinamis -->
          <div v-if="canManageRoles" class="space-y-3 rounded-xl border border-slate-200 bg-slate-50 p-4">
            <h4 class="flex items-center gap-1.5 text-sm font-extrabold text-slate-900">
              <Shield class="h-4 w-4 text-indigo-600" />
              Peran &amp; Checklist Hak Akses (RBAC)
            </h4>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="r in rolesList"
                :key="r.id"
                type="button"
                class="rounded-lg border border-slate-300 bg-white px-2.5 py-1 font-bold text-slate-700 hover:border-sky-500 hover:text-sky-700"
                @click="selectRoleForEdit(r.id)"
              >
                Edit: {{ r.name }}
              </button>
            </div>

            <form class="space-y-3 rounded-lg border border-slate-200 bg-white p-3" @submit.prevent="saveRole">
              <input v-model="roleForm.name" required placeholder="Nama peran (mis. Peneliti Banjir)" class="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 font-bold" />
              <input v-model="roleForm.description" placeholder="Deskripsi singkat peran" class="w-full rounded-lg border border-slate-300 px-2.5 py-1.5" />
              <div class="max-h-48 space-y-2 overflow-y-auto pr-1">
                <div v-for="grp in permGroups" :key="grp.group_name" class="space-y-1">
                  <div class="text-[10px] font-extrabold text-slate-500 uppercase">{{ grp.group_name }}</div>
                  <label
                    v-for="perm in grp.permissions"
                    :key="perm.code"
                    class="flex items-center gap-2 text-[11px] font-medium text-slate-700"
                  >
                    <input
                      v-model="roleForm.permissionCodes"
                      type="checkbox"
                      :value="perm.code"
                      class="rounded border-slate-300 text-indigo-600"
                    />
                    <span>{{ perm.name }}</span>
                    <span class="font-mono text-[10px] text-slate-400">({{ perm.code }})</span>
                  </label>
                </div>
              </div>
              <button type="submit" class="w-full rounded-lg bg-indigo-700 py-1.5 font-bold text-white hover:bg-indigo-800">
                {{ roleForm.id ? 'Simpan Perubahan Peran' : 'Buat Peran Baru' }}
              </button>
            </form>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
