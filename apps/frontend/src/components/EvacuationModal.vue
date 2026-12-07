<script setup lang="ts">
import { Download, Plus, ShieldAlert, Trash2, X } from 'lucide-vue-next'
import { computed, reactive, ref } from 'vue'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'
import { badgeHazardAHC, labelHazardAHC } from '@/utils/format'

const props = defineProps<{
  open: boolean
  readOnly?: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const auth = useAuthStore()
const store = useDashboardStore()

const canWrite = computed(() => !props.readOnly && auth.hasPermission('evacuation:write'))
const filterGampongId = ref<number | ''>('')
const showForm = ref(false)
const saving = ref(false)
const errorMsg = ref('')

const hubGampong = computed(() => store.gampongs.find((g) => g.is_evacuation_hub))

const form = reactive({
  gampongId: null as number | null,
  namaLokasi: '',
  asalLat: 4.4818,
  asalLng: 97.9776,
  tujuanNama: 'Titik Kumpul Utama Gampong Sidodadi',
  tujuanLat: 4.4616536,
  tujuanLng: 97.9679661,
  ahcHazardLevel: 'belum_diklasifikasi',
  kedalamanCm: 50 as number | null,
  periodeBulan: '2026-05',
  catatan: '',
})

const filteredSnapshots = computed(() => {
  if (!filterGampongId.value) return store.snapshots
  return store.snapshots.filter((s) => s.gampong_id === Number(filterGampongId.value))
})

function openCreateForm() {
  const g = store.activeGampong
  const hub = hubGampong.value
  form.gampongId = g?.id ?? null
  form.namaLokasi = g ? `Titik Lokasi ${g.nama}` : ''
  form.asalLat = g?.center?.lat ?? 4.4818
  form.asalLng = g?.center?.lng ?? 97.9776
  form.tujuanNama = hub ? `Titik Kumpul ${hub.nama}` : 'Titik Kumpul Utama Gampong Sidodadi'
  form.tujuanLat = hub?.center?.lat ?? 4.4616536
  form.tujuanLng = hub?.center?.lng ?? 97.9679661
  form.ahcHazardLevel = 'belum_diklasifikasi'
  form.kedalamanCm = 40
  form.periodeBulan = `${store.selectedYear}-${String(store.selectedMonth || 5).padStart(2, '0')}`
  form.catatan = ''
  errorMsg.value = ''
  showForm.value = true
}

async function handleCreate() {
  if (!form.namaLokasi.trim()) {
    errorMsg.value = 'Nama lokasi snapshot wajib diisi'
    return
  }
  saving.value = true
  errorMsg.value = ''
  try {
    await api.createEvacuationSnapshot({
      gampong_id: form.gampongId,
      nama_lokasi: form.namaLokasi.trim(),
      asal_lat: form.asalLat,
      asal_lng: form.asalLng,
      tujuan_nama: form.tujuanNama.trim(),
      tujuan_lat: form.tujuanLat,
      tujuan_lng: form.tujuanLng,
      ahc_hazard_level: form.ahcHazardLevel,
      ahc_parameters: {
        metode: 'AHC (siap kalibrasi parameter dosen)',
        kedalaman_cm: form.kedalamanCm,
      },
      route_geojson: {
        type: 'LineString',
        coordinates: [
          [form.asalLng, form.asalLat],
          [form.tujuanLng, form.tujuanLat],
        ],
      },
      kedalaman_cm: form.kedalamanCm,
      periode_bulan: form.periodeBulan,
      catatan: form.catatan.trim(),
    })
    await store.refreshSnapshots()
    showForm.value = false
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : 'Gagal menyimpan snapshot evakuasi'
  } finally {
    saving.value = false
  }
}

async function handleDelete(id: number) {
  if (!window.confirm('Hapus snapshot lokasi evakuasi ini?')) return
  await api.deleteEvacuationSnapshot(id)
  await store.refreshSnapshots()
}

function exportJSON() {
  const blob = new Blob([JSON.stringify(filteredSnapshots.value, null, 2)], {
    type: 'application/json',
  })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `snapshot-evakuasi-langsa-${new Date().toISOString().slice(0, 10)}.json`
  a.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <div
    v-if="props.open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-[#0B1F3A]/65 p-4 backdrop-blur-xs"
  >
    <div
      class="flex max-h-[90vh] w-full max-w-4xl flex-col overflow-hidden rounded-xl border border-[#DCE4EE] bg-white shadow-2xl"
    >
      <div class="flex items-center justify-between border-b-2 border-[#C89B3C] bg-[#0B1F3A] px-5 py-4 text-white">
        <div>
          <h3 class="flex items-center gap-2 text-base font-extrabold">
            <ShieldAlert class="h-5 w-5 text-teal-300" />
            Snapshot Lokasi &amp; Jalur Evakuasi Banjir
          </h3>
          <p class="text-xs text-slate-300">
            Titik kumpul utama: Gampong Sidodadi · Atribut kelas bahaya AHC disiapkan fleksibel menunggu finalisasi dosen
          </p>
        </div>
        <button
          type="button"
          class="rounded-lg p-1 text-slate-300 hover:bg-white/10 hover:text-white"
          @click="emit('close')"
        >
          <X class="h-5 w-5" />
        </button>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[#DCE4EE] bg-[#F8FAFC] px-5 py-3 text-xs">
        <div class="flex items-center gap-2">
          <select
            v-model="filterGampongId"
            class="gov-select max-w-xs text-xs font-semibold"
          >
            <option value="">Semua Gampong</option>
            <option v-for="g in store.gampongs" :key="g.id" :value="g.id">
              {{ g.nama }}
            </option>
          </select>
        </div>

        <div class="flex items-center gap-2">
          <button
            type="button"
            class="gov-btn-secondary"
            @click="exportJSON"
          >
            <Download class="h-3.5 w-3.5" />
            Ekspor JSON
          </button>
          <button
            v-if="canWrite"
            type="button"
            class="gov-btn-primary"
            @click="openCreateForm"
          >
            <Plus class="h-3.5 w-3.5" />
            Simpan Snapshot Lokasi
          </button>
        </div>
      </div>

      <div class="flex-1 space-y-4 overflow-y-auto bg-[#F4F7FA] p-5 text-xs">
        <!-- Form Tambah Snapshot -->
        <form
          v-if="showForm"
          class="gov-card space-y-3 border-l-4 border-l-teal-600 p-4"
          @submit.prevent="handleCreate"
        >
          <div class="flex items-center justify-between">
            <h4 class="text-sm font-extrabold text-[#0B1F3A]">Simpan Snapshot Lokasi Evakuasi Baru</h4>
            <button
              type="button"
              class="font-bold text-[#0E5A8A] hover:underline"
              @click="showForm = false"
            >
              Tutup Form
            </button>
          </div>

          <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
            <div class="md:col-span-2">
              <label class="gov-label">Nama Lokasi / Skenario *</label>
              <input
                v-model="form.namaLokasi"
                type="text"
                required
                placeholder="Contoh: Permukiman Sungai Pauh Dekat Matang Seulimeng"
                class="gov-input"
              />
            </div>
            <div>
              <label class="gov-label">Gampong Asal</label>
              <select v-model="form.gampongId" class="gov-select">
                <option :value="null">— Umum —</option>
                <option v-for="g in store.gampongs" :key="g.id" :value="g.id">
                  {{ g.nama }}
                </option>
              </select>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3 md:grid-cols-4">
            <div>
              <label class="gov-label">Lintang Asal</label>
              <input v-model.number="form.asalLat" type="number" step="0.000001" class="gov-input font-mono-tabular" />
            </div>
            <div>
              <label class="gov-label">Bujur Asal</label>
              <input v-model.number="form.asalLng" type="number" step="0.000001" class="gov-input font-mono-tabular" />
            </div>
            <div>
              <label class="gov-label">Kelas Bahaya AHC</label>
              <select v-model="form.ahcHazardLevel" class="gov-select">
                <option value="belum_diklasifikasi">Belum Diklasifikasi</option>
                <option value="rendah">Rendah</option>
                <option value="sedang">Sedang</option>
                <option value="tinggi">Tinggi</option>
                <option value="sangat_tinggi">Sangat Tinggi</option>
              </select>
            </div>
            <div>
              <label class="gov-label">Kedalaman (cm)</label>
              <input v-model.number="form.kedalamanCm" type="number" step="1" min="0" class="gov-input tabular-nums" />
            </div>
          </div>

          <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
            <div>
              <label class="gov-label">Titik Kumpul Tujuan</label>
              <input v-model="form.tujuanNama" type="text" class="gov-input" />
            </div>
            <div>
              <label class="gov-label">Lintang Tujuan</label>
              <input v-model.number="form.tujuanLat" type="number" step="0.000001" class="gov-input font-mono-tabular" />
            </div>
            <div>
              <label class="gov-label">Bujur Tujuan</label>
              <input v-model.number="form.tujuanLng" type="number" step="0.000001" class="gov-input font-mono-tabular" />
            </div>
          </div>

          <div>
            <label class="gov-label">Catatan Evakuasi</label>
            <textarea v-model="form.catatan" rows="2" class="gov-textarea" />
          </div>

          <div v-if="errorMsg" class="font-bold text-red-700">{{ errorMsg }}</div>

          <div class="flex justify-end">
            <button type="submit" :disabled="saving" class="gov-btn-primary">
              {{ saving ? 'Menyimpan...' : 'Simpan Snapshot ke Database' }}
            </button>
          </div>
        </form>

        <!-- Daftar Snapshot -->
        <div
          v-if="filteredSnapshots.length === 0"
          class="rounded-xl border border-dashed border-[#CBD5E1] bg-white py-10 text-center text-slate-500"
        >
          Belum ada snapshot lokasi evakuasi tersimpan.
        </div>

        <div class="grid grid-cols-1 gap-3 md:grid-cols-2">
          <div
            v-for="snap in filteredSnapshots"
            :key="snap.id"
            class="gov-card flex flex-col justify-between p-4"
          >
            <div>
              <div class="flex items-start justify-between gap-2">
                <div>
                  <h4 class="text-sm font-extrabold text-[#0B1F3A]">{{ snap.nama_lokasi }}</h4>
                  <p class="text-[11px] font-semibold text-[#0E5A8A]">
                    {{ snap.gampong_nama || 'Lintas Wilayah' }}
                    <span v-if="snap.periode_bulan"> · Periode {{ snap.periode_bulan }}</span>
                  </p>
                </div>
                <button
                  v-if="canWrite"
                  type="button"
                  title="Hapus snapshot"
                  class="rounded-lg p-1 text-slate-400 hover:bg-red-50 hover:text-red-600"
                  @click="handleDelete(snap.id)"
                >
                  <Trash2 class="h-4 w-4" />
                </button>
              </div>

              <div class="mt-2 flex flex-wrap gap-1.5">
                <span :class="['rounded-full border px-2 py-0.5 text-[10px] font-bold', badgeHazardAHC(snap.ahc_hazard_level)]">
                  {{ labelHazardAHC(snap.ahc_hazard_level) }}
                </span>
                <span
                  v-if="snap.kedalaman_cm !== null"
                  class="tabular-nums rounded-full border border-red-200 bg-red-50 px-2 py-0.5 text-[10px] font-bold text-red-700"
                >
                  Kedalaman {{ snap.kedalaman_cm }} cm
                </span>
              </div>

              <div class="font-mono-tabular mt-2.5 space-y-1 rounded-lg border border-[#DCE4EE] bg-[#F8FAFC] p-2.5 text-[11px] text-slate-600">
                <div>
                  <span class="font-sans font-bold text-slate-700">Asal:</span>
                  {{ snap.asal_lat.toFixed(5) }}, {{ snap.asal_lng.toFixed(5) }}
                </div>
                <div>
                  <span class="font-sans font-bold text-teal-800">Tujuan:</span>
                  {{ snap.tujuan_nama }} ({{ snap.tujuan_lat.toFixed(5) }}, {{ snap.tujuan_lng.toFixed(5) }})
                </div>
              </div>

              <p v-if="snap.catatan" class="mt-2 text-slate-600">
                {{ snap.catatan }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
