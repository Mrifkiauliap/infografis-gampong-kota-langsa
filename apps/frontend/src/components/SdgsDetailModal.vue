<script setup lang="ts">
import { CheckCircle2, ClipboardList, X } from 'lucide-vue-next'
import { computed } from 'vue'
import { useDashboardStore } from '@/stores/dashboard'
import { formatPeriode } from '@/utils/format'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const store = useDashboardStore()
const gampong = computed(() => store.activeGampong)
</script>

<template>
  <div
    v-if="props.open && gampong"
    class="fixed inset-0 z-50 flex items-center justify-center bg-[#0B1F3A]/65 p-4 backdrop-blur-xs"
  >
    <div
      class="flex max-h-[88vh] w-full max-w-3xl flex-col overflow-hidden rounded-xl border border-[#DCE4EE] bg-white shadow-2xl"
    >
      <div class="flex items-center justify-between border-b-2 border-[#C89B3C] bg-[#0B1F3A] px-5 py-4 text-white">
        <div>
          <h3 class="text-base font-extrabold">
            Detail Parameter Manual SDGs — {{ gampong.nama }}
          </h3>
          <p class="text-xs text-[#F3D78D]">
            Periode {{ formatPeriode(store.selectedYear, store.selectedMonth) }} · Input Form Manual Petugas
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

      <div class="flex-1 space-y-4 overflow-y-auto bg-[#F8FAFC] p-5">
        <div
          v-if="gampong.sdg_scores.length === 0"
          class="rounded-xl border border-dashed border-[#CBD5E1] bg-white py-10 text-center text-xs text-slate-500"
        >
          Belum ada data SDGs pada periode ini. Petugas dapat menginput form parameter SDGs pada menu Dashboard Petugas.
        </div>

        <div
          v-for="sdg in gampong.sdg_scores"
          :key="sdg.code"
          class="gov-card p-4"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-3">
              <div
                class="flex h-10 w-10 items-center justify-center rounded-xl text-xs font-extrabold text-white shadow-xs"
                :style="{ backgroundColor: sdg.color_hex }"
              >
                {{ sdg.code }}
              </div>
              <div>
                <h4 class="text-sm font-extrabold text-[#0B1F3A]">{{ sdg.title }}</h4>
                <div class="flex items-center gap-2 text-[11px] text-slate-500">
                  <span class="inline-flex items-center gap-1 font-semibold text-[#0E5A8A]">
                    <CheckCircle2 class="h-3 w-3" />
                    {{
                      sdg.score_source === 'calculated'
                        ? 'Dihitung dari Parameter Manual'
                        : 'Input Skor Manual Petugas'
                    }}
                  </span>
                </div>
              </div>
            </div>

            <div class="tabular-nums text-right">
              <span class="text-lg font-black text-[#0B1F3A]">{{ sdg.score.toFixed(1) }}</span>
              <span class="text-xs font-bold text-slate-500"> / 100</span>
            </div>
          </div>

          <div class="mt-2.5 h-2 w-full overflow-hidden rounded-full bg-slate-100">
            <div
              class="h-full rounded-full transition-all"
              :style="{ width: `${Math.min(100, Math.max(0, sdg.score))}%`, backgroundColor: sdg.color_hex }"
            />
          </div>

          <p v-if="sdg.notes" class="mt-2 text-xs text-slate-600">
            {{ sdg.notes }}
          </p>

          <!-- Tabel Rincian Parameter Manual -->
          <div v-if="sdg.parameters.length > 0" class="mt-3 rounded-xl border border-[#DCE4EE] bg-[#F8FAFC] p-3">
            <div class="mb-2 flex items-center gap-1.5 text-[11px] font-extrabold text-[#0B1F3A]">
              <ClipboardList class="h-3.5 w-3.5 text-[#0E5A8A]" />
              Rincian Parameter Input Manual
            </div>
            <div class="divide-y divide-[#DCE4EE] text-xs">
              <div
                v-for="(p, idx) in sdg.parameters"
                :key="idx"
                class="flex flex-wrap items-center justify-between gap-2 py-1.5"
              >
                <div>
                  <div class="font-semibold text-slate-800">{{ p.param_name }}</div>
                  <div v-if="p.notes" class="text-[11px] text-slate-500">{{ p.notes }}</div>
                </div>
                <div class="font-mono-tabular font-bold text-[#0E5A8A]">
                  {{ p.param_value }}
                  <span v-if="p.target_value">/ {{ p.target_value }}</span>
                  {{ p.unit }}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
