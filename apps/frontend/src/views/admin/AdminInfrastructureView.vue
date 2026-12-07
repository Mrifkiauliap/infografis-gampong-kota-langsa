<script setup lang="ts">
import { Pencil, Plus, Trash2 } from 'lucide-vue-next'
import { computed, onMounted, reactive, ref } from 'vue'
import SpatialDrawMap from '@/components/SpatialDrawMap.vue'
import { api } from '@/services/api'
import { useDashboardStore } from '@/stores/dashboard'
import type { GeoJSONGeometry, InfrastructurePlan } from '@/types/api'

const store = useDashboardStore()

const saving = ref(false)
const editingId = ref<number | null>(null)
const errorMessage = ref('')
const successMessage = ref('')

const form = reactive({
  gampong_id: 0,
  nama_rencana: '',
  kategori: 'Tanggul & Drainase',
  status_rencana: 'diusulkan' as InfrastructurePlan['status_rencana'],
  tahun_target: 2026 as number | null,
  bulan_target: 6 as number | null,
  estimasi_biaya: null as number | null,
  latitude: 4.474 as number | null,
  longitude: 97.968 as number | null,
  deskripsi: '',
})

const mapPoint = computed<GeoJSONGeometry | null>({
  get: () =>
    form.latitude !== null && form.longitude !== null
      ? { type: 'Point', coordinates: [form.longitude, form.latitude] }
      : null,
  set: (val) => {
    if (val?.type === 'Point' && Array.isArray(val.coordinates)) {
      form.longitude = Number(val.coordinates[0])
      form.latitude = Number(val.coordinates[1])
    } else {
      form.latitude = null
      form.longitude = null
    }
  },
})

function resetForm() {
  editingId.value = null
  form.gampong_id = store.gampongs[0]?.id ?? 0
  form.nama_rencana = ''
  form.kategori = 'Tanggul & Drainase'
  form.status_rencana = 'diusulkan'
  form.tahun_target = 2026
  form.bulan_target = 6
  form.estimasi_biaya = null
  form.latitude = 4.474
  form.longitude = 97.968
  form.deskripsi = ''
}

function editPlan(p: InfrastructurePlan) {
  editingId.value = p.id
  form.gampong_id = p.gampong_id
  form.nama_rencana = p.nama_rencana
  form.kategori = p.kategori
  form.status_rencana = p.status_rencana
  form.tahun_target = p.tahun_target
  form.bulan_target = p.bulan_target
  form.estimasi_biaya = p.estimasi_biaya
  form.latitude = p.latitude
  form.longitude = p.longitude
  form.deskripsi = p.deskripsi || ''
}

async function savePlan() {
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    const payload = { ...form }
    if (editingId.value) {
      await api.updateInfrastructurePlan(editingId.value, payload)
      successMessage.value = 'Rencana infrastruktur diperbarui'
    } else {
      await api.createInfrastructurePlan(payload)
      successMessage.value = 'Rencana infrastruktur baru disimpan'
    }
    await store.refreshInfrastructurePlans()
    resetForm()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan rencana infrastruktur'
  } finally {
    saving.value = false
  }
}

async function removePlan(p: InfrastructurePlan) {
  if (!window.confirm(`Hapus rencana "${p.nama_rencana}"?`)) return
  errorMessage.value = ''
  try {
    await api.deleteInfrastructurePlan(p.id)
    await store.refreshInfrastructurePlans()
    if (editingId.value === p.id) resetForm()
    successMessage.value = 'Rencana dihapus'
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menghapus rencana'
  }
}

onMounted(async () => {
  if (!store.bootstrap) await store.initDashboard()
  await store.refreshInfrastructurePlans()
  if (!form.gampong_id && store.gampongs[0]) {
    form.gampong_id = store.gampongs[0].id
  }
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
        <div class="rounded-xl border border-[#F3D78D] border-l-4 border-l-[#C89B3C] bg-[#FFFBEB] px-3.5 py-2.5 text-xs text-[#0B1F3A]">
          Klik peta Kota Langsa untuk menaruh pinpoint lokasi rencana pembangunan fisik.
        </div>
        <SpatialDrawMap
          mode="point"
          v-model="mapPoint"
          accent-color="#0e5a8a"
          height-class="h-[420px]"
        />
      </div>

      <section class="gov-card p-5 lg:col-span-6">
        <div class="mb-3 flex items-center justify-between border-b border-[#DCE4EE] pb-2.5">
          <h2 class="text-sm font-extrabold text-[#0B1F3A]">
            {{ editingId ? 'Edit Rencana Infrastruktur' : 'Tambah Rencana Infrastruktur' }}
          </h2>
          <button v-if="editingId" type="button" class="gov-btn-secondary px-2.5 py-1 text-xs" @click="resetForm">
            <Plus class="h-3.5 w-3.5" />
            <span>Baru</span>
          </button>
        </div>

        <form class="space-y-3 text-xs" @submit.prevent="savePlan">
          <div>
            <label class="gov-label">Nama Rencana / Kegiatan *</label>
            <input v-model="form.nama_rencana" required placeholder="Misal: Normalisasi Drainase Primer Lorong II" class="gov-input" />
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Gampong Sasaran *</label>
              <select v-model.number="form.gampong_id" required class="gov-select">
                <option v-for="g in store.gampongs" :key="g.id" :value="g.id">{{ g.nama }}</option>
              </select>
            </div>
            <div>
              <label class="gov-label">Kategori Infrastruktur</label>
              <input v-model="form.kategori" required class="gov-input" />
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-3">
            <div>
              <label class="gov-label">Status</label>
              <select v-model="form.status_rencana" class="gov-select">
                <option value="diusulkan">Diusulkan</option>
                <option value="perencanaan">Perencanaan</option>
                <option value="prioritas">Prioritas</option>
                <option value="berjalan">Berjalan</option>
                <option value="selesai">Selesai</option>
              </select>
            </div>
            <div>
              <label class="gov-label">Tahun Target</label>
              <input v-model.number="form.tahun_target" type="number" class="gov-input tabular-nums" />
            </div>
            <div>
              <label class="gov-label">Estimasi Biaya (Rp)</label>
              <input v-model.number="form.estimasi_biaya" type="number" step="1000" min="0" class="gov-input tabular-nums" />
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Latitude</label>
              <input v-model.number="form.latitude" type="number" step="any" class="gov-input font-mono-tabular" />
            </div>
            <div>
              <label class="gov-label">Longitude</label>
              <input v-model.number="form.longitude" type="number" step="any" class="gov-input font-mono-tabular" />
            </div>
          </div>

          <div>
            <label class="gov-label">Deskripsi Teknis</label>
            <textarea v-model="form.deskripsi" rows="2" class="gov-textarea" />
          </div>

          <div class="flex justify-end gap-2 pt-1">
            <button type="submit" :disabled="saving" class="gov-btn-navy">
              {{ saving ? 'Menyimpan...' : editingId ? 'Perbarui Rencana' : 'Simpan Rencana' }}
            </button>
          </div>
        </form>
      </section>
    </div>

    <section class="gov-card p-5">
      <h3 class="mb-3 text-sm font-extrabold text-[#0B1F3A]">
        Daftar Rencana Infrastruktur ({{ store.infrastructurePlans.length }})
      </h3>
      <div class="overflow-x-auto rounded-xl border border-[#DCE4EE]">
        <table class="gov-table">
          <thead>
            <tr>
              <th>Nama Rencana</th>
              <th>Gampong</th>
              <th>Kategori</th>
              <th>Status</th>
              <th>Target</th>
              <th class="text-right">Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in store.infrastructurePlans" :key="p.id">
              <td class="font-bold text-[#0B1F3A]">{{ p.nama_rencana }}</td>
              <td class="text-slate-600">{{ p.gampong_nama }}</td>
              <td>{{ p.kategori }}</td>
              <td>
                <span class="rounded-full border border-amber-200 bg-amber-50 px-2.5 py-0.5 text-[10px] font-bold text-amber-800 uppercase">
                  {{ p.status_rencana }}
                </span>
              </td>
              <td class="tabular-nums">{{ p.tahun_target || '-' }}</td>
              <td class="text-right">
                <div class="inline-flex gap-1.5">
                  <button type="button" class="gov-btn-secondary p-1.5" @click="editPlan(p)">
                    <Pencil class="h-3.5 w-3.5" />
                  </button>
                  <button type="button" class="gov-btn-danger p-1.5" @click="removePlan(p)">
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
