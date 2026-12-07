<script setup lang="ts">
import { Download, Trash2 } from 'lucide-vue-next'
import { computed, onMounted, reactive, ref } from 'vue'
import SpatialDrawMap from '@/components/SpatialDrawMap.vue'
import { api } from '@/services/api'
import { useDashboardStore } from '@/stores/dashboard'
import type { GeoJSONGeometry } from '@/types/api'

const store = useDashboardStore()

const saving = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const form = reactive({
  gampong_id: null as number | null,
  nama_lokasi: '',
  asal_lat: 4.4785,
  asal_lng: 97.9635,
  tujuan_nama: 'Titik Kumpul Utama Gampong Sidodadi',
  tujuan_lat: 4.4743,
  tujuan_lng: 97.9776,
  ahc_hazard_level: 'sedang',
  kedalaman_cm: null as number | null,
  periode_bulan: '2026-05',
  catatan: '',
})

const mapPoint = computed<GeoJSONGeometry | null>({
  get: () => ({ type: 'Point', coordinates: [form.asal_lng, form.asal_lat] }),
  set: (val) => {
    if (val?.type === 'Point' && Array.isArray(val.coordinates)) {
      form.asal_lng = Number(val.coordinates[0])
      form.asal_lat = Number(val.coordinates[1])
    }
  },
})

async function createSnapshot() {
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    await api.createEvacuationSnapshot({
      gampong_id: form.gampong_id,
      nama_lokasi: form.nama_lokasi.trim(),
      asal_lat: Number(form.asal_lat),
      asal_lng: Number(form.asal_lng),
      tujuan_nama: form.tujuan_nama.trim(),
      tujuan_lat: Number(form.tujuan_lat),
      tujuan_lng: Number(form.tujuan_lng),
      ahc_hazard_level: form.ahc_hazard_level,
      kedalaman_cm: form.kedalaman_cm,
      periode_bulan: form.periode_bulan,
      catatan: form.catatan.trim(),
      route_geojson: {
        type: 'LineString',
        coordinates: [
          [Number(form.asal_lng), Number(form.asal_lat)],
          [Number(form.tujuan_lng), Number(form.tujuan_lat)],
        ],
      },
    })
    successMessage.value = 'Snapshot evakuasi baru berhasil dicatat'
    form.nama_lokasi = ''
    form.kedalaman_cm = null
    form.catatan = ''
    await store.refreshSnapshots()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan snapshot evakuasi'
  } finally {
    saving.value = false
  }
}

async function removeSnapshot(id: number) {
  if (!window.confirm('Hapus snapshot evakuasi ini?')) return
  errorMessage.value = ''
  try {
    await api.deleteEvacuationSnapshot(id)
    await store.refreshSnapshots()
    successMessage.value = 'Snapshot dihapus'
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menghapus snapshot'
  }
}

function downloadJSON() {
  const blob = new Blob([JSON.stringify(store.snapshots, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `evacuation-snapshots-langsa-${new Date().toISOString().slice(0, 10)}.json`
  a.click()
  URL.revokeObjectURL(url)
}

onMounted(() => {
  void store.refreshSnapshots()
})
</script>

<template>
  <div class="space-y-5">
    <div v-if="errorMessage" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs font-bold text-red-700">
      {{ errorMessage }}
    </div>
    <div v-if="successMessage" class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-bold text-emerald-700">
      {{ successMessage }}
    </div>

    <div class="grid gap-5 lg:grid-cols-12">
      <div class="space-y-2.5 lg:col-span-6">
        <div class="rounded-xl border border-[#BFE0F5] border-l-4 border-l-teal-600 bg-[#F0F7FC] px-3.5 py-2.5 text-xs text-[#0B1F3A]">
          Klik pada peta Kota Langsa untuk menaruh pinpoint lokasi awal evakuasi. Rute ditarik menuju <strong>Gampong Sidodadi</strong>.
        </div>
        <SpatialDrawMap
          mode="point"
          v-model="mapPoint"
          accent-color="#0d9488"
          height-class="h-[400px]"
        />
      </div>

      <section class="gov-card p-5 lg:col-span-6">
        <h2 class="mb-3 border-b border-[#DCE4EE] pb-2.5 text-sm font-extrabold text-[#0B1F3A]">
          Catat Snapshot Evakuasi Baru
        </h2>
        <form class="space-y-3 text-xs" @submit.prevent="createSnapshot">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Nama Lokasi Kejadian *</label>
              <input v-model="form.nama_lokasi" required placeholder="Misal: Dusun Muara Alue Dua" class="gov-input" />
            </div>
            <div>
              <label class="gov-label">Gampong Terkait</label>
              <select v-model="form.gampong_id" class="gov-select">
                <option :value="null">— Lintas Wilayah —</option>
                <option v-for="g in store.gampongs" :key="g.id" :value="g.id">{{ g.nama }}</option>
              </select>
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Lat Asal</label>
              <input v-model.number="form.asal_lat" type="number" step="any" required class="gov-input font-mono-tabular" />
            </div>
            <div>
              <label class="gov-label">Lng Asal</label>
              <input v-model.number="form.asal_lng" type="number" step="any" required class="gov-input font-mono-tabular" />
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-3">
            <div>
              <label class="gov-label">Level Bahaya AHC</label>
              <select v-model="form.ahc_hazard_level" class="gov-select">
                <option value="belum_diklasifikasi">Belum Diklasifikasi</option>
                <option value="rendah">Rendah</option>
                <option value="sedang">Sedang</option>
                <option value="tinggi">Tinggi</option>
                <option value="sangat_tinggi">Sangat Tinggi</option>
              </select>
            </div>
            <div>
              <label class="gov-label">Kedalaman (cm)</label>
              <input v-model.number="form.kedalaman_cm" type="number" step="0.5" min="0" class="gov-input tabular-nums" />
            </div>
            <div>
              <label class="gov-label">Periode Bulan</label>
              <input v-model="form.periode_bulan" type="month" class="gov-input font-mono-tabular" />
            </div>
          </div>

          <div>
            <label class="gov-label">Titik Tujuan Evakuasi</label>
            <input v-model="form.tujuan_nama" required class="gov-input" />
          </div>

          <div>
            <label class="gov-label">Catatan Lapangan</label>
            <textarea v-model="form.catatan" rows="2" class="gov-textarea" />
          </div>

          <div class="flex justify-end pt-1">
            <button type="submit" :disabled="saving" class="gov-btn-primary">
              {{ saving ? 'Menyimpan...' : 'Simpan Snapshot Evakuasi' }}
            </button>
          </div>
        </form>
      </section>
    </div>

    <section class="gov-card p-5">
      <div class="mb-3 flex items-center justify-between">
        <h3 class="text-sm font-extrabold text-[#0B1F3A]">Daftar Snapshot Evakuasi ({{ store.snapshots.length }})</h3>
        <button type="button" class="gov-btn-secondary" @click="downloadJSON">
          <Download class="h-3.5 w-3.5" />
          <span>Unduh JSON</span>
        </button>
      </div>

      <div class="overflow-x-auto rounded-xl border border-[#DCE4EE]">
        <table class="gov-table">
          <thead>
            <tr>
              <th>Lokasi</th>
              <th>Tujuan</th>
              <th>Level Bahaya</th>
              <th>Kedalaman</th>
              <th>Periode</th>
              <th class="text-right">Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in store.snapshots" :key="s.id">
              <td class="font-bold text-[#0B1F3A]">{{ s.nama_lokasi }}</td>
              <td class="text-slate-600">{{ s.tujuan_nama }}</td>
              <td>
                <span class="rounded-full border border-amber-200 bg-amber-50 px-2.5 py-0.5 text-[10px] font-bold text-amber-800 uppercase">
                  {{ s.ahc_hazard_level.replace(/_/g, ' ') }}
                </span>
              </td>
              <td class="font-mono-tabular">{{ s.kedalaman_cm ?? '-' }} cm</td>
              <td class="font-mono-tabular">{{ s.periode_bulan || '-' }}</td>
              <td class="text-right">
                <button type="button" class="gov-btn-danger p-1.5" @click="removeSnapshot(s.id)">
                  <Trash2 class="h-3.5 w-3.5" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
