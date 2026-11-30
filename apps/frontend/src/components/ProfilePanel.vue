<script setup lang="ts">
import {
  Activity,
  BarChart3,
  Building2,
  Compass,
  Image as ImageIcon,
  Layers,
  ShieldCheck,
  Trees,
  Users,
  Waves,
} from 'lucide-vue-next'
import { computed } from 'vue'
import ProtectedImage from '@/components/ProtectedImage.vue'
import { useDashboardStore } from '@/stores/dashboard'
import { formatPeriode } from '@/utils/format'

const props = defineProps<{
  readOnly?: boolean
}>()

const emit = defineEmits<{
  (e: 'open-sdgs'): void
  (e: 'open-evacuation'): void
  (e: 'open-infrastructure'): void
}>()

const store = useDashboardStore()
const gampong = computed(() => store.activeGampong)

const gampongSnapshotsCount = computed(() => {
  if (!gampong.value) return 0
  return store.snapshots.filter((s) => s.gampong_id === gampong.value?.id).length
})

const gampongPlansCount = computed(() => {
  if (!gampong.value) return 0
  return store.infrastructurePlans.filter((p) => p.gampong_id === gampong.value?.id).length
})

function barColorClass(key: string): string {
  switch (key) {
    case 'green':
      return 'bg-emerald-500'
    case 'amber':
      return 'bg-amber-500'
    case 'red':
      return 'bg-red-500'
    default:
      return 'bg-sky-600'
  }
}
</script>

<template>
  <aside
    class="flex h-full w-full shrink-0 flex-col border-l border-slate-200 bg-white lg:w-[360px]"
  >
    <div class="flex items-center justify-between border-b border-slate-200 px-4 py-3">
      <div>
        <h2 class="text-xs font-extrabold tracking-wider text-slate-800 uppercase">
          Profil Gampong
        </h2>
        <p class="text-[11px] font-medium text-slate-500">
          {{ formatPeriode(store.selectedYear, store.selectedMonth) }}
        </p>
      </div>
      <span
        v-if="gampong?.is_evacuation_hub"
        class="inline-flex items-center gap-1 rounded-full border border-teal-300 bg-teal-50 px-2.5 py-0.5 text-[10px] font-extrabold text-teal-800"
      >
        <ShieldCheck class="h-3 w-3" />
        Titik Kumpul Evakuasi
      </span>
    </div>

    <div v-if="store.loadingProfile" class="flex-1 space-y-3 p-4">
      <div class="h-24 animate-pulse rounded-xl bg-slate-100" />
      <div class="h-36 animate-pulse rounded-xl bg-slate-100" />
      <div class="h-44 animate-pulse rounded-xl bg-slate-100" />
    </div>

    <div v-else-if="gampong" class="flex-1 space-y-4 overflow-y-auto px-4 py-3">
      <!-- Identitas Gampong -->
      <div class="rounded-xl border border-slate-200 bg-slate-50/70 p-3">
        <div class="flex items-start justify-between gap-2">
          <div>
            <h3 class="text-sm font-extrabold text-slate-900">{{ gampong.nama }}</h3>
            <p class="text-[11px] font-semibold text-sky-700">
              Kecamatan {{ gampong.kecamatan.nama }} · {{ gampong.kota }}
            </p>
          </div>
          <span
            class="shrink-0 rounded-md bg-white px-2 py-0.5 text-[10px] font-bold text-slate-600 shadow-2xs ring-1 ring-slate-200"
          >
            {{ gampong.kategori || 'Gampong Sasaran' }}
          </span>
        </div>
        <p class="mt-2 text-xs leading-relaxed text-slate-600">
          {{ gampong.deskripsi || 'Belum ada deskripsi profil gampong.' }}
        </p>
        <div
          v-if="gampong.center"
          class="mt-2 flex items-center gap-1 font-mono text-[10px] text-slate-500"
        >
          <Compass class="h-3 w-3 text-sky-600" />
          <span>Pusat BIG: {{ gampong.center.lat.toFixed(5) }}° LU, {{ gampong.center.lng.toFixed(5) }}° BT</span>
        </div>
      </div>

      <!-- Galeri Foto Gampong -->
      <div class="space-y-2">
        <div class="flex items-center justify-between">
          <h4 class="flex items-center gap-1.5 text-xs font-extrabold text-slate-800">
            <ImageIcon class="h-3.5 w-3.5 text-sky-600" />
            Dokumentasi Lapangan
          </h4>
          <span class="text-[10px] font-semibold text-slate-400">
            {{ gampong.gallery.length }} Foto
          </span>
        </div>
        <div v-if="gampong.gallery.length > 0" class="grid grid-cols-2 gap-2">
          <div
            v-for="item in gampong.gallery.slice(0, 4)"
            :key="item.id"
            class="overflow-hidden rounded-lg border border-slate-200 bg-slate-100"
          >
            <ProtectedImage
              :endpoint="item.file_endpoint"
              :alt="item.title || gampong.nama"
              class-name="h-20 w-full"
            />
            <div class="truncate px-2 py-1 text-[10px] font-semibold text-slate-700">
              {{ item.title || 'Dokumentasi' }}
            </div>
          </div>
        </div>
        <div
          v-else
          class="rounded-xl border border-dashed border-slate-300 bg-slate-50 px-3 py-4 text-center text-[11px] text-slate-500"
        >
          {{
            props.readOnly
              ? 'Belum ada foto dokumentasi untuk gampong ini.'
              : 'Belum ada foto diunggah untuk gampong ini. Admin dapat mengunggah foto pada menu Kelola Data.'
          }}
        </div>
      </div>

      <!-- Skor SDGs Desa (Bulanan / Parameter Manual) -->
      <div class="space-y-2 rounded-xl border border-slate-200 bg-white p-3 shadow-2xs">
        <div class="flex items-center justify-between">
          <h4 class="text-xs font-extrabold text-slate-800">
            Skor SDGs Gampong
          </h4>
          <button
            type="button"
            class="text-[11px] font-bold text-sky-700 hover:underline"
            @click="emit('open-sdgs')"
          >
            Lihat Parameter Detail →
          </button>
        </div>

        <div v-if="gampong.sdg_scores.length > 0" class="grid grid-cols-3 gap-2">
          <button
            v-for="sdg in gampong.sdg_scores"
            :key="sdg.code"
            type="button"
            class="flex flex-col items-center rounded-lg border border-slate-200 bg-slate-50/70 p-2 text-center transition hover:border-sky-300 hover:bg-sky-50/40"
            @click="emit('open-sdgs')"
          >
            <div
              class="flex h-10 w-10 items-center justify-center rounded-full text-xs font-extrabold text-white shadow-sm"
              :style="{ backgroundColor: sdg.color_hex }"
            >
              {{ Math.round(sdg.score) }}
            </div>
            <div class="mt-1 text-[10px] font-bold text-slate-800">{{ sdg.code }}</div>
            <div class="line-clamp-2 text-[9px] leading-tight text-slate-500">
              {{ sdg.title }}
            </div>
          </button>
        </div>
        <div v-else class="py-3 text-center text-[11px] text-slate-500">
          Belum ada input SDGs untuk periode {{ formatPeriode(store.selectedYear, store.selectedMonth) }}.
        </div>
      </div>

      <!-- Statistik Utama -->
      <div class="space-y-2">
        <div class="flex items-center justify-between">
          <h4 class="flex items-center gap-1.5 text-xs font-extrabold text-slate-800">
            <BarChart3 class="h-3.5 w-3.5 text-sky-600" />
            Statistik Utama
          </h4>
          <span class="text-[10px] font-medium text-slate-400">
            {{ gampong.statistics?.sumber_data || 'Belum diisi' }}
          </span>
        </div>

        <div class="grid grid-cols-2 gap-2 text-xs">
          <div class="rounded-lg border border-slate-200 bg-slate-50 p-2.5">
            <div class="flex items-center gap-1 text-[10px] font-semibold text-slate-500">
              <Layers class="h-3 w-3 text-sky-600" /> Luas Wilayah
            </div>
            <div class="mt-0.5 font-extrabold text-slate-900">
              {{ gampong.statistics?.luas_wilayah_km2 ?? '—' }} km²
            </div>
          </div>

          <div class="rounded-lg border border-slate-200 bg-slate-50 p-2.5">
            <div class="flex items-center gap-1 text-[10px] font-semibold text-slate-500">
              <Users class="h-3 w-3 text-indigo-600" /> Penduduk / KK
            </div>
            <div class="mt-0.5 font-extrabold text-slate-900">
              {{ (gampong.statistics?.jumlah_penduduk ?? 0).toLocaleString('id-ID') }} /
              {{ (gampong.statistics?.kepala_keluarga ?? 0).toLocaleString('id-ID') }}
            </div>
          </div>

          <div class="rounded-lg border border-slate-200 bg-slate-50 p-2.5">
            <div class="flex items-center gap-1 text-[10px] font-semibold text-slate-500">
              <Waves class="h-3 w-3 text-cyan-600" /> Garis Pantai
            </div>
            <div class="mt-0.5 font-extrabold text-slate-900">
              {{ gampong.statistics?.garis_pantai_km ?? 0 }} km
            </div>
          </div>

          <div class="rounded-lg border border-slate-200 bg-slate-50 p-2.5">
            <div class="flex items-center gap-1 text-[10px] font-semibold text-slate-500">
              <Trees class="h-3 w-3 text-emerald-600" /> Mangrove &amp; RTH
            </div>
            <div class="mt-0.5 font-extrabold text-slate-900">
              {{ gampong.statistics?.ekosistem_mangrove_ha ?? 0 }} ha
            </div>
          </div>
        </div>
      </div>

      <!-- Indikator Kunci -->
      <div class="space-y-2 rounded-xl border border-slate-200 bg-white p-3">
        <h4 class="flex items-center gap-1.5 text-xs font-extrabold text-slate-800">
          <Activity class="h-3.5 w-3.5 text-emerald-600" />
          Indikator Kunci Lapangan
        </h4>
        <div v-if="gampong.key_indicators.length > 0" class="space-y-2">
          <div v-for="ind in gampong.key_indicators" :key="ind.code" class="space-y-1">
            <div class="flex items-center justify-between text-[11px] font-bold">
              <span class="text-slate-700">{{ ind.label }}</span>
              <span class="font-mono text-slate-900">{{ ind.value }}{{ ind.unit }}</span>
            </div>
            <div class="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
              <div
                :class="['h-full rounded-full transition-all', barColorClass(ind.color_key)]"
                :style="{ width: `${Math.min(100, Math.max(0, ind.value))}%` }"
              />
            </div>
          </div>
        </div>
        <div v-else class="py-2 text-center text-[11px] text-slate-500">
          Belum ada indikator kunci pada periode ini.
        </div>
      </div>

      <!-- Ringkasan Cepat Snapshot & Rencana Infrastruktur -->
      <div class="grid grid-cols-2 gap-2 pb-2">
        <button
          type="button"
          class="flex flex-col items-start rounded-xl border border-teal-200 bg-teal-50/60 p-2.5 text-left transition hover:bg-teal-100/70"
          @click="emit('open-evacuation')"
        >
          <span class="flex items-center gap-1 text-[10px] font-extrabold text-teal-800">
            <ShieldCheck class="h-3.5 w-3.5" /> Snapshot Evakuasi
          </span>
          <span class="mt-0.5 text-xs font-extrabold text-slate-900">
            {{ gampongSnapshotsCount }} Lokasi Tersimpan
          </span>
        </button>

        <button
          type="button"
          class="flex flex-col items-start rounded-xl border border-orange-200 bg-orange-50/60 p-2.5 text-left transition hover:bg-orange-100/70"
          @click="emit('open-infrastructure')"
        >
          <span class="flex items-center gap-1 text-[10px] font-extrabold text-orange-800">
            <Building2 class="h-3.5 w-3.5" /> Rencana Ke Depan
          </span>
          <span class="mt-0.5 text-xs font-extrabold text-slate-900">
            {{ gampongPlansCount }} Program Tercatat
          </span>
        </button>
      </div>
    </div>
  </aside>
</template>
