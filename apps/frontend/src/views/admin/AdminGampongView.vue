<script setup lang="ts">
import { Plus, Trash2, Upload } from 'lucide-vue-next'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import ProtectedImage from '@/components/ProtectedImage.vue'
import { api } from '@/services/api'
import { useDashboardStore } from '@/stores/dashboard'
import type { GampongProfile, IndicatorItem } from '@/types/api'
import { NAMA_BULAN } from '@/utils/format'

const store = useDashboardStore()

const selectedSlug = ref('')
const tahun = ref(2026)
const bulan = ref(5)
const detail = ref<GampongProfile | null>(null)
const loading = ref(false)
const saving = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const profileForm = reactive({
  kecamatan_id: 1,
  kode_gampong: '',
  slug: '',
  nama: '',
  kategori: '',
  deskripsi: '',
  center_lat: null as number | null,
  center_lng: null as number | null,
  is_evacuation_hub: false,
  status: 'active' as 'active' | 'draft',
})

const statsForm = reactive({
  luas_wilayah_km2: null as number | null,
  jumlah_penduduk: null as number | null,
  kepala_keluarga: null as number | null,
  garis_pantai_km: null as number | null,
  ekosistem_mangrove_ha: null as number | null,
  sumber_data: '',
})

const indicatorsForm = ref<IndicatorItem[]>([])

const mediaTitle = ref('')
const mediaCaption = ref('')
const mediaIsCover = ref(false)
const mediaFile = ref<File | null>(null)
const uploadingMedia = ref(false)

const years = computed(() => {
  const s = new Set<number>(store.bootstrap?.available_years ?? [2026])
  s.add(2026)
  s.add(2025)
  return Array.from(s).sort((a, b) => b - a)
})

async function loadDetail() {
  if (!selectedSlug.value) return
  loading.value = true
  errorMessage.value = ''
  try {
    const res = await api.getGampongDetail(selectedSlug.value, tahun.value, bulan.value)
    detail.value = res
    profileForm.kecamatan_id = res.kecamatan.id
    profileForm.kode_gampong = res.kode_gampong
    profileForm.slug = res.slug
    profileForm.nama = res.nama
    profileForm.kategori = res.kategori
    profileForm.deskripsi = res.deskripsi
    profileForm.center_lat = res.center?.lat ?? null
    profileForm.center_lng = res.center?.lng ?? null
    profileForm.is_evacuation_hub = res.is_evacuation_hub
    profileForm.status = res.status

    statsForm.luas_wilayah_km2 = res.statistics?.luas_wilayah_km2 ?? null
    statsForm.jumlah_penduduk = res.statistics?.jumlah_penduduk ?? null
    statsForm.kepala_keluarga = res.statistics?.kepala_keluarga ?? null
    statsForm.garis_pantai_km = res.statistics?.garis_pantai_km ?? null
    statsForm.ekosistem_mangrove_ha = res.statistics?.ekosistem_mangrove_ha ?? null
    statsForm.sumber_data = res.statistics?.sumber_data ?? ''

    indicatorsForm.value = res.key_indicators.map((i) => ({ ...i }))
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal memuat profil gampong'
  } finally {
    loading.value = false
  }
}

async function saveProfile() {
  if (!detail.value) return
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    await api.updateGampong(detail.value.id, { ...profileForm })
    successMessage.value = 'Profil gampong berhasil disimpan'
    await loadDetail()
    await store.refreshActiveGampong()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal memperbarui profil'
  } finally {
    saving.value = false
  }
}

async function saveStatistics() {
  if (!detail.value) return
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    await api.upsertStatistics(detail.value.id, {
      tahun: tahun.value,
      bulan: bulan.value,
      ...statsForm,
    })
    successMessage.value = 'Statistik bulanan berhasil disimpan'
    await loadDetail()
    await store.refreshActiveGampong()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan statistik'
  } finally {
    saving.value = false
  }
}

function addIndicatorRow() {
  indicatorsForm.value.push({
    code: '',
    label: '',
    value: 0,
    unit: '',
    color_key: 'sky',
  })
}

function removeIndicatorRow(idx: number) {
  indicatorsForm.value.splice(idx, 1)
}

async function saveIndicators() {
  if (!detail.value) return
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    const cleaned = indicatorsForm.value.filter((i) => i.code.trim() && i.label.trim())
    await api.replaceIndicators(detail.value.id, {
      tahun: tahun.value,
      bulan: bulan.value,
      indicators: cleaned,
    })
    successMessage.value = 'Indikator kunci bulanan disimpan'
    await loadDetail()
    await store.refreshActiveGampong()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan indikator kunci'
  } finally {
    saving.value = false
  }
}

function onSelectFile(event: Event) {
  const target = event.target as HTMLInputElement
  mediaFile.value = target.files?.[0] ?? null
}

async function handleUploadMedia() {
  if (!detail.value || !mediaFile.value) return
  uploadingMedia.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    await api.uploadMedia(
      detail.value.id,
      mediaFile.value,
      mediaTitle.value.trim() || mediaFile.value.name,
      mediaCaption.value.trim(),
      mediaIsCover.value,
    )
    successMessage.value = 'Foto dokumentasi gampong diunggah'
    mediaTitle.value = ''
    mediaCaption.value = ''
    mediaIsCover.value = false
    mediaFile.value = null
    await loadDetail()
    await store.refreshActiveGampong()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal mengunggah foto'
  } finally {
    uploadingMedia.value = false
  }
}

async function removeMedia(id: number) {
  if (!window.confirm('Hapus foto dokumentasi ini?')) return
  errorMessage.value = ''
  try {
    await api.deleteMedia(id)
    successMessage.value = 'Foto dihapus'
    await loadDetail()
    await store.refreshActiveGampong()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menghapus foto'
  }
}

watch([selectedSlug, tahun, bulan], loadDetail)

onMounted(async () => {
  if (!store.bootstrap) {
    await store.initDashboard()
  }
  tahun.value = store.selectedYear
  bulan.value = store.selectedMonth
  selectedSlug.value = store.activeSlug || store.gampongs[0]?.slug || ''
})
</script>

<template>
  <div class="space-y-5">
    <!-- Filter Gampong & Periode -->
    <div class="gov-card grid grid-cols-2 gap-3 p-4 sm:flex sm:flex-wrap sm:items-end">
      <div class="col-span-2 sm:min-w-[220px] sm:flex-1">
        <label class="gov-label uppercase">Gampong</label>
        <select v-model="selectedSlug" class="gov-select font-bold">
          <option v-for="g in store.gampongs" :key="g.slug" :value="g.slug">
            {{ g.nama }}
          </option>
        </select>
      </div>
      <div class="col-span-1">
        <label class="gov-label uppercase">Bulan</label>
        <select v-model.number="bulan" class="gov-select font-semibold">
          <option v-for="(label, idx) in NAMA_BULAN" :key="idx" :value="idx">{{ label }}</option>
        </select>
      </div>
      <div class="col-span-1">
        <label class="gov-label uppercase">Tahun</label>
        <select v-model.number="tahun" class="gov-select font-mono-tabular font-semibold">
          <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
        </select>
      </div>
    </div>

    <div v-if="errorMessage" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs font-bold text-red-700">
      {{ errorMessage }}
    </div>
    <div v-if="successMessage" class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-bold text-emerald-700">
      {{ successMessage }}
    </div>

    <div v-if="loading" class="py-10 text-center text-xs text-slate-400">Memuat data gampong...</div>

    <div v-else-if="detail" class="grid gap-5 lg:grid-cols-2">
      <!-- Profil Utama -->
      <section class="gov-card p-5">
        <h2 class="mb-3 border-b border-[#DCE4EE] pb-2.5 text-sm font-extrabold text-[#0B1F3A]">
          Profil Wilayah Gampong
        </h2>
        <form class="space-y-3 text-xs" @submit.prevent="saveProfile">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Nama Gampong</label>
              <input v-model="profileForm.nama" required class="gov-input" />
            </div>
            <div>
              <label class="gov-label">Kategori Wilayah</label>
              <input v-model="profileForm.kategori" class="gov-input" />
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-3">
            <div>
              <label class="gov-label">Lat Pusat</label>
              <input v-model.number="profileForm.center_lat" type="number" step="any" class="gov-input font-mono-tabular" />
            </div>
            <div>
              <label class="gov-label">Lng Pusat</label>
              <input v-model.number="profileForm.center_lng" type="number" step="any" class="gov-input font-mono-tabular" />
            </div>
            <div>
              <label class="gov-label">Status</label>
              <select v-model="profileForm.status" class="gov-select">
                <option value="active">Aktif (Publik)</option>
                <option value="draft">Draft</option>
              </select>
            </div>
          </div>

          <label class="flex cursor-pointer items-center gap-2 font-bold text-teal-800">
            <input v-model="profileForm.is_evacuation_hub" type="checkbox" class="rounded border-slate-300 accent-teal-700" />
            <span>Tandai sebagai Titik Kumpul Evakuasi Utama</span>
          </label>

          <div>
            <label class="gov-label">Deskripsi Singkat</label>
            <textarea v-model="profileForm.deskripsi" rows="3" class="gov-textarea" />
          </div>

          <div class="flex justify-end">
            <button type="submit" :disabled="saving" class="gov-btn-primary">
              Simpan Profil
            </button>
          </div>
        </form>
      </section>

      <!-- Statistik Bulanan -->
      <section class="gov-card p-5">
        <h2 class="mb-3 border-b border-[#DCE4EE] pb-2.5 text-sm font-extrabold text-[#0B1F3A]">
          Statistik Demografi &amp; Pesisir ({{ NAMA_BULAN[bulan] }} {{ tahun }})
        </h2>
        <form class="space-y-3 text-xs" @submit.prevent="saveStatistics">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Luas Wilayah (km²)</label>
              <input v-model.number="statsForm.luas_wilayah_km2" type="number" step="any" class="gov-input tabular-nums" />
            </div>
            <div>
              <label class="gov-label">Jumlah Penduduk (jiwa)</label>
              <input v-model.number="statsForm.jumlah_penduduk" type="number" class="gov-input tabular-nums" />
            </div>
            <div>
              <label class="gov-label">Kepala Keluarga (KK)</label>
              <input v-model.number="statsForm.kepala_keluarga" type="number" class="gov-input tabular-nums" />
            </div>
            <div>
              <label class="gov-label">Garis Pantai (km)</label>
              <input v-model.number="statsForm.garis_pantai_km" type="number" step="any" class="gov-input tabular-nums" />
            </div>
            <div>
              <label class="gov-label">Ekosistem Mangrove (ha)</label>
              <input v-model.number="statsForm.ekosistem_mangrove_ha" type="number" step="any" class="gov-input tabular-nums" />
            </div>
            <div>
              <label class="gov-label">Sumber Data</label>
              <input v-model="statsForm.sumber_data" type="text" class="gov-input" />
            </div>
          </div>

          <div class="flex justify-end pt-2">
            <button type="submit" :disabled="saving" class="gov-btn-navy">
              Simpan Statistik Bulanan
            </button>
          </div>
        </form>
      </section>

      <!-- Indikator Kunci Bulanan -->
      <section class="gov-card p-5">
        <div class="mb-3 flex items-center justify-between border-b border-[#DCE4EE] pb-2.5">
          <h2 class="text-sm font-extrabold text-[#0B1F3A]">Indikator Kunci Gampong</h2>
          <button type="button" class="gov-btn-secondary px-2.5 py-1 text-xs" @click="addIndicatorRow">
            <Plus class="h-3.5 w-3.5" />
            <span>Tambah Baris</span>
          </button>
        </div>

        <div class="space-y-2 text-xs">
          <div
            v-for="(ind, idx) in indicatorsForm"
            :key="idx"
            class="grid grid-cols-2 gap-2 rounded-lg border border-[#DCE4EE] bg-[#F8FAFC] p-2 sm:grid-cols-12 sm:border-0 sm:bg-transparent sm:p-0"
          >
            <input v-model="ind.code" placeholder="Kode" class="gov-input font-mono-tabular col-span-1 sm:col-span-2" />
            <input v-model="ind.unit" placeholder="Satuan" class="gov-input col-span-1 sm:order-4 sm:col-span-3" />
            <input v-model="ind.label" placeholder="Label Indikator" class="gov-input col-span-2 sm:order-2 sm:col-span-4" />
            <input v-model.number="ind.value" type="number" step="any" placeholder="Nilai" class="gov-input tabular-nums col-span-2 sm:order-3 sm:col-span-2" />
            <button type="button" class="gov-btn-danger col-span-2 px-0 sm:order-5 sm:col-span-1" @click="removeIndicatorRow(idx)">
              <Trash2 class="h-3.5 w-3.5" />
              <span class="sm:hidden">Hapus Baris</span>
            </button>
          </div>

          <div class="flex justify-end pt-2">
            <button type="button" :disabled="saving" class="gov-btn-primary" @click="saveIndicators">
              Simpan Indikator Kunci
            </button>
          </div>
        </div>
      </section>

      <!-- Galeri Foto Dokumentasi -->
      <section class="gov-card p-5">
        <h2 class="mb-3 border-b border-[#DCE4EE] pb-2.5 text-sm font-extrabold text-[#0B1F3A]">
          Galeri Foto Dokumentasi ({{ detail.gallery.length }})
        </h2>

        <form class="mb-4 space-y-2.5 rounded-xl border border-[#DCE4EE] bg-[#F8FAFC] p-3.5 text-xs" @submit.prevent="handleUploadMedia">
          <input type="file" accept="image/*" required class="w-full text-xs" @change="onSelectFile" />
          <div class="grid gap-2 sm:grid-cols-2">
            <input v-model="mediaTitle" placeholder="Judul foto" class="gov-input" />
            <input v-model="mediaCaption" placeholder="Keterangan lokasi" class="gov-input" />
          </div>
          <div class="flex items-center justify-between">
            <label class="flex items-center gap-1.5 font-semibold text-slate-700">
              <input v-model="mediaIsCover" type="checkbox" class="rounded border-slate-300 accent-[#0E5A8A]" />
              <span>Jadikan foto sampul</span>
            </label>
            <button type="submit" :disabled="uploadingMedia || !mediaFile" class="gov-btn-navy px-3 py-1.5">
              <Upload class="h-3.5 w-3.5" />
              <span>{{ uploadingMedia ? 'Mengunggah...' : 'Unggah Foto' }}</span>
            </button>
          </div>
        </form>

        <div class="grid gap-2.5 sm:grid-cols-2">
          <div v-for="m in detail.gallery" :key="m.id" class="overflow-hidden rounded-xl border border-[#DCE4EE] bg-white">
            <ProtectedImage :endpoint="m.file_endpoint" :alt="m.title" class-name="h-28 w-full object-cover" />
            <div class="flex items-center justify-between p-2.5 text-xs">
              <div class="min-w-0">
                <div class="truncate font-bold text-[#0B1F3A]">{{ m.title }}</div>
                <div class="truncate text-[10px] text-slate-500">{{ m.caption || '-' }}</div>
              </div>
              <button type="button" class="gov-btn-danger p-1.5" @click="removeMedia(m.id)">
                <Trash2 class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>
