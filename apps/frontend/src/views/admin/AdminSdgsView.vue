<script setup lang="ts">
import { Plus, Save, Trash2 } from 'lucide-vue-next'
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '@/services/api'
import { useDashboardStore } from '@/stores/dashboard'
import type { SDGScoreItem } from '@/types/api'
import { NAMA_BULAN } from '@/utils/format'

const store = useDashboardStore()

const selectedSlug = ref('')
const gampongId = ref<number | null>(null)
const tahun = ref(2026)
const bulan = ref(5)
const scores = ref<SDGScoreItem[]>([])
const loading = ref(false)
const saving = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const years = computed(() => {
  const s = new Set<number>(store.bootstrap?.available_years ?? [2026])
  s.add(2026)
  s.add(2025)
  return Array.from(s).sort((a, b) => b - a)
})

async function loadSDGs() {
  if (!selectedSlug.value) return
  loading.value = true
  errorMessage.value = ''
  try {
    const res = await api.getGampongDetail(selectedSlug.value, tahun.value, bulan.value)
    gampongId.value = res.id
    scores.value = res.sdg_scores.map((s) => ({
      ...s,
      notes: s.notes || '',
      parameters: (s.parameters || []).map((p) => ({ ...p })),
    }))
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal memuat skor SDGs'
  } finally {
    loading.value = false
  }
}

function addParameter(sdg: SDGScoreItem) {
  sdg.parameters.push({
    param_name: '',
    param_value: 0,
    target_value: 100,
    unit: '%',
    notes: '',
  })
}

function removeParameter(sdg: SDGScoreItem, idx: number) {
  sdg.parameters.splice(idx, 1)
}

async function saveAllSDGs() {
  if (!gampongId.value) return
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    await api.upsertSDGs(gampongId.value, {
      tahun: tahun.value,
      bulan: bulan.value,
      scores: scores.value.map((s) => ({
        code: s.code,
        score: Number(s.score) || 0,
        score_source: s.score_source,
        notes: s.notes || '',
        parameters: s.parameters.filter((p) => p.param_name.trim()),
      })),
    })
    successMessage.value = `Matriks SDGs periode ${NAMA_BULAN[bulan.value]} ${tahun.value} tersimpan`
    await loadSDGs()
    await store.refreshActiveGampong()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan matriks SDGs'
  } finally {
    saving.value = false
  }
}

watch([selectedSlug, tahun, bulan], loadSDGs)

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
  <div class="space-y-4">
    <div class="gov-card flex flex-col gap-3 p-4 lg:flex-row lg:items-end lg:justify-between">
      <div class="grid grid-cols-2 gap-3 sm:flex sm:flex-wrap sm:items-end">
        <div class="col-span-2 sm:min-w-[220px]">
          <label class="gov-label uppercase">Gampong</label>
          <select v-model="selectedSlug" class="gov-select font-bold">
            <option v-for="g in store.gampongs" :key="g.slug" :value="g.slug">{{ g.nama }}</option>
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

      <button
        type="button"
        :disabled="saving || scores.length === 0"
        class="gov-btn-primary w-full justify-center sm:w-auto"
        @click="saveAllSDGs"
      >
        <Save class="h-3.5 w-3.5" />
        <span>{{ saving ? 'Menyimpan...' : 'Simpan Semua Skor SDGs' }}</span>
      </button>
    </div>

    <div v-if="errorMessage" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs font-bold text-red-700">
      {{ errorMessage }}
    </div>
    <div v-if="successMessage" class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-bold text-emerald-700">
      {{ successMessage }}
    </div>

    <div v-if="loading" class="py-10 text-center text-xs text-slate-400">Memuat indikator SDGs...</div>

    <div v-else class="grid gap-4 lg:grid-cols-2">
      <div
        v-for="sdg in scores"
        :key="sdg.code"
        class="gov-card space-y-3 p-4 text-xs"
      >
        <div class="flex items-start justify-between gap-2 border-b border-[#DCE4EE] pb-2.5">
          <div class="flex items-center gap-2.5">
            <span
              class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl text-[11px] font-extrabold text-white shadow-2xs"
              :style="{ backgroundColor: sdg.color_hex }"
            >
              {{ sdg.code }}
            </span>
            <div>
              <div class="font-extrabold text-[#0B1F3A]">{{ sdg.title }}</div>
              <div class="tabular-nums text-[10px] text-slate-500">{{ sdg.parameters.length }} parameter pendukung</div>
            </div>
          </div>

          <div class="flex items-center gap-1.5">
            <select v-model="sdg.score_source" class="gov-select w-auto px-2 py-1 text-[11px] font-semibold">
              <option value="calculated">Otomatis</option>
              <option value="manual">Manual</option>
            </select>
            <input
              v-model.number="sdg.score"
              type="number"
              step="0.1"
              min="0"
              max="100"
              class="gov-input font-mono-tabular w-20 px-2 py-1 text-right font-bold"
            />
          </div>
        </div>

        <input
          v-model="sdg.notes"
          placeholder="Catatan capaian indikator SDGs ini..."
          class="gov-input bg-[#F8FAFC]"
        />

        <div class="space-y-1.5">
          <div
            v-for="(p, idx) in sdg.parameters"
            :key="idx"
            class="grid grid-cols-2 gap-1.5 rounded-lg border border-[#DCE4EE] bg-[#F8FAFC] p-2 sm:grid-cols-12 sm:border-0 sm:bg-transparent sm:p-0"
          >
            <input v-model="p.param_name" placeholder="Parameter" class="gov-input col-span-2 sm:col-span-5" />
            <input v-model.number="p.param_value" type="number" step="any" placeholder="Nilai" class="gov-input tabular-nums col-span-1 sm:col-span-2" />
            <input v-model.number="p.target_value" type="number" step="any" placeholder="Target" class="gov-input tabular-nums col-span-1 sm:col-span-2" />
            <input v-model="p.unit" placeholder="Satuan" class="gov-input col-span-2 sm:col-span-2" />
            <button type="button" class="gov-btn-danger col-span-2 px-0 sm:col-span-1" @click="removeParameter(sdg, idx)">
              <Trash2 class="h-3.5 w-3.5" />
              <span class="sm:hidden">Hapus Parameter</span>
            </button>
          </div>
          <button
            type="button"
            class="gov-btn-secondary px-2.5 py-1 text-[11px]"
            @click="addParameter(sdg)"
          >
            <Plus class="h-3 w-3" />
            <span>Tambah Parameter</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
