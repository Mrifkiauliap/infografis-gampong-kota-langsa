<script setup lang="ts">
import { Building2, Plus, Trash2, X } from 'lucide-vue-next'
import { computed, reactive, ref } from 'vue'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'
import { badgeStatusRencana, formatRupiah } from '@/utils/format'

const props = defineProps<{
  open: boolean
  readOnly?: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const auth = useAuthStore()
const store = useDashboardStore()

const canWrite = computed(() => !props.readOnly && auth.hasPermission('infrastructure:write'))
const filterGampongId = ref<number | ''>('')
const showForm = ref(false)
const saving = ref(false)
const errorMsg = ref('')

const form = reactive({
  gampongId: 0,
  namaRencana: '',
  kategori: 'Drainase & Banjir',
  statusRencana: 'diusulkan',
  tahunTarget: 2027 as number | null,
  bulanTarget: 3 as number | null,
  estimasiBiaya: null as number | null,
  deskripsi: '',
})

const filteredPlans = computed(() => {
  if (!filterGampongId.value) return store.infrastructurePlans
  return store.infrastructurePlans.filter((p) => p.gampong_id === Number(filterGampongId.value))
})

function openCreate() {
  form.gampongId = store.activeGampong?.id || store.gampongs[0]?.id || 0
  form.namaRencana = ''
  form.kategori = 'Drainase & Banjir'
  form.statusRencana = 'diusulkan'
  form.tahunTarget = 2027
  form.bulanTarget = 3
  form.estimasiBiaya = null
  form.deskripsi = ''
  errorMsg.value = ''
  showForm.value = true
}

async function handleCreate() {
  if (!form.gampongId || !form.namaRencana.trim()) {
    errorMsg.value = 'Gampong dan nama rencana wajib diisi'
    return
  }
  saving.value = true
  errorMsg.value = ''
  try {
    await api.createInfrastructurePlan({
      gampong_id: form.gampongId,
      nama_rencana: form.namaRencana.trim(),
      kategori: form.kategori,
      status_rencana: form.statusRencana,
      tahun_target: form.tahunTarget,
      bulan_target: form.bulanTarget,
      estimasi_biaya: form.estimasiBiaya,
      latitude: store.activeGampong?.center?.lat ?? null,
      longitude: store.activeGampong?.center?.lng ?? null,
      deskripsi: form.deskripsi.trim(),
    })
    await store.refreshInfrastructurePlans()
    showForm.value = false
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : 'Gagal menambah rencana infrastruktur'
  } finally {
    saving.value = false
  }
}

async function handleDelete(id: number) {
  if (!window.confirm('Hapus rencana infrastruktur ini?')) return
  await api.deleteInfrastructurePlan(id)
  await store.refreshInfrastructurePlans()
}
</script>

<template>
  <div
    v-if="props.open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4 backdrop-blur-xs"
  >
    <div
      class="flex max-h-[90vh] w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl"
    >
      <div class="flex items-center justify-between border-b border-slate-200 bg-slate-900 px-5 py-4 text-white">
        <div>
          <h3 class="flex items-center gap-2 text-base font-extrabold">
            <Building2 class="h-5 w-5 text-orange-400" />
            Database Rencana Infrastruktur &amp; Tata Ruang ke Depan
          </h3>
          <p class="text-xs text-slate-300">
            Catatan program mitigasi abrasi, drainase, evakuasi, dan tata ruang 5 gampong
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

      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 bg-slate-50 px-5 py-3 text-xs">
        <select
          v-model="filterGampongId"
          class="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 font-semibold"
        >
          <option value="">Semua Gampong</option>
          <option v-for="g in store.gampongs" :key="g.id" :value="g.id">
            {{ g.nama }}
          </option>
        </select>

        <button
          v-if="canWrite"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg bg-orange-600 px-3 py-1.5 font-bold text-white hover:bg-orange-500"
          @click="openCreate"
        >
          <Plus class="h-3.5 w-3.5" />
          Tambah Rencana ke Depan
        </button>
      </div>

      <div class="flex-1 space-y-4 overflow-y-auto p-5 text-xs">
        <form
          v-if="showForm"
          class="space-y-3 rounded-xl border border-orange-200 bg-orange-50/70 p-4"
          @submit.prevent="handleCreate"
        >
          <div class="flex items-center justify-between">
            <h4 class="text-sm font-extrabold text-orange-950">Tambah Usulan Rencana Infrastruktur</h4>
            <button type="button" class="font-bold text-orange-800 hover:underline" @click="showForm = false">
              Batal
            </button>
          </div>

          <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
            <div class="md:col-span-2">
              <label class="mb-1 block font-bold text-slate-700">Nama Program / Infrastruktur *</label>
              <input
                v-model="form.namaRencana"
                type="text"
                required
                placeholder="Contoh: Pembangunan Tanggul Penahan Abrasi Sungai Pauh"
                class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2"
              />
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-700">Gampong Sasaran *</label>
              <select v-model.number="form.gampongId" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-2">
                <option v-for="g in store.gampongs" :key="g.id" :value="g.id">
                  {{ g.nama }}
                </option>
              </select>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3 md:grid-cols-4">
            <div>
              <label class="mb-1 block font-bold text-slate-700">Kategori</label>
              <select v-model="form.kategori" class="w-full rounded-lg border border-slate-300 bg-white px-2 py-1.5">
                <option value="Penahan Abrasi">Penahan Abrasi</option>
                <option value="Drainase & Banjir">Drainase &amp; Banjir</option>
                <option value="Jalur & Titik Evakuasi">Jalur &amp; Titik Evakuasi</option>
                <option value="Air Bersih & Sanitasi">Air Bersih &amp; Sanitasi</option>
                <option value="Tata Ruang & Permukiman">Tata Ruang &amp; Permukiman</option>
                <option value="Lingkungan & SDA">Lingkungan &amp; SDA</option>
              </select>
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-700">Status</label>
              <select v-model="form.statusRencana" class="w-full rounded-lg border border-slate-300 bg-white px-2 py-1.5">
                <option value="diusulkan">Diusulkan</option>
                <option value="perencanaan">Perencanaan</option>
                <option value="prioritas">Prioritas</option>
                <option value="berjalan">Berjalan</option>
                <option value="selesai">Selesai</option>
              </select>
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-700">Target Tahun</label>
              <input v-model.number="form.tahunTarget" type="number" min="2025" max="2045" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5" />
            </div>
            <div>
              <label class="mb-1 block font-bold text-slate-700">Estimasi Biaya (Rp)</label>
              <input v-model.number="form.estimasiBiaya" type="number" min="0" step="1000000" placeholder="Opsional" class="w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5" />
            </div>
          </div>

          <div>
            <label class="mb-1 block font-bold text-slate-700">Uraian Teknis &amp; Manfaat</label>
            <textarea v-model="form.deskripsi" rows="2" class="w-full rounded-lg border border-slate-300 bg-white p-2" />
          </div>

          <div v-if="errorMsg" class="font-bold text-red-700">{{ errorMsg }}</div>

          <div class="flex justify-end">
            <button
              type="submit"
              :disabled="saving"
              class="rounded-xl bg-orange-600 px-4 py-2 font-bold text-white shadow hover:bg-orange-500 disabled:opacity-50"
            >
              {{ saving ? 'Menyimpan...' : 'Simpan Rencana' }}
            </button>
          </div>
        </form>

        <div class="space-y-2.5">
          <div
            v-for="plan in filteredPlans"
            :key="plan.id"
            class="flex items-start justify-between gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-2xs"
          >
            <div class="space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <h4 class="text-sm font-extrabold text-slate-900">{{ plan.nama_rencana }}</h4>
                <span :class="['rounded-full border px-2 py-0.5 text-[10px] font-bold uppercase', badgeStatusRencana(plan.status_rencana)]">
                  {{ plan.status_rencana }}
                </span>
              </div>
              <div class="text-[11px] font-semibold text-sky-700">
                {{ plan.gampong_nama }} · {{ plan.kategori }}
                <span v-if="plan.tahun_target"> · Target {{ plan.tahun_target }}</span>
                <span v-if="plan.estimasi_biaya"> · Estimasi {{ formatRupiah(plan.estimasi_biaya) }}</span>
              </div>
              <p v-if="plan.deskripsi" class="leading-relaxed text-slate-600">
                {{ plan.deskripsi }}
              </p>
            </div>
            <button
              v-if="canWrite"
              type="button"
              title="Hapus rencana"
              class="shrink-0 rounded-lg p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600"
              @click="handleDelete(plan.id)"
            >
              <Trash2 class="h-4 w-4" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
