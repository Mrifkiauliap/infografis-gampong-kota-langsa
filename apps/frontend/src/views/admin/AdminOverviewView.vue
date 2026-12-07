<script setup lang="ts">
import {
  ArrowRight,
  BarChart3,
  Building2,
  FolderTree,
  Landmark,
  Layers,
  MapPinned,
  PencilRuler,
  ShieldAlert,
  Users,
} from 'lucide-vue-next'
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'

const auth = useAuthStore()
const store = useDashboardStore()

const geometryBreakdown = computed(() => {
  const counts = { polygon: 0, point: 0, line: 0, mixed: 0 }
  for (const l of store.allLayers) {
    if (l.geometry_type in counts) {
      counts[l.geometry_type] += 1
    }
  }
  return counts
})

const shortcuts = computed(() => {
  const items = [
    {
      to: '/admin/indikator',
      title: 'Hierarki Kategori & Indikator Kustom',
      desc: 'Susun kategori/sub-kategori legenda dan atur tipe geometri Poligon, Pinpoint, atau Garis.',
      icon: FolderTree,
      accent: 'border-indigo-200 bg-indigo-50 text-indigo-800',
      perms: ['layers:manage'],
    },
    {
      to: '/admin/peta-input',
      title: 'Studio Digitasi Peta Kota Langsa',
      desc: 'Plot poligon mangrove/abrasi, tandai pinpoint fasilitas, atau gambar jalur drainase & jalan.',
      icon: PencilRuler,
      accent: 'border-[#BFE0F5] bg-[#F0F7FC] text-[#0E5A8A]',
      perms: ['features:write', 'layers:manage', 'imports:run'],
    },
    {
      to: '/admin/gampong',
      title: 'Profil, Statistik & Galeri Gampong',
      desc: 'Perbarui data profil gampong, statistik bulanan, indikator kunci, serta foto dokumentasi.',
      icon: MapPinned,
      accent: 'border-emerald-200 bg-emerald-50 text-emerald-800',
      perms: ['gampong:write'],
    },
    {
      to: '/admin/sdgs',
      title: 'Matriks SDGs Desa Bulanan',
      desc: 'Input parameter & skor 18 indikator SDGs untuk setiap periode bulan dan tahun.',
      icon: BarChart3,
      accent: 'border-amber-200 bg-amber-50 text-amber-900',
      perms: ['gampong:write'],
    },
    {
      to: '/admin/evakuasi',
      title: 'Snapshot Evakuasi & Rute Aman',
      desc: 'Catat titik lokasi rawan beserta rute evakuasi menuju Gampong Sidodadi.',
      icon: ShieldAlert,
      accent: 'border-teal-200 bg-teal-50 text-teal-800',
      perms: ['evacuation:write'],
    },
    {
      to: '/admin/infrastruktur',
      title: 'Rencana Pembangunan Infrastruktur',
      desc: 'Kelola usulan fisik, anggaran estimasi, status progres, dan koordinat proyek.',
      icon: Building2,
      accent: 'border-orange-200 bg-orange-50 text-orange-800',
      perms: ['infrastructure:write'],
    },
    {
      to: '/admin/pengguna',
      title: 'Pengguna & Peran RBAC Dinamis',
      desc: 'Kelola akun petugas dan matriks permission tiap peran tanpa hardcode.',
      icon: Users,
      accent: 'border-[#DCE4EE] bg-[#F8FAFC] text-[#0B1F3A]',
      perms: ['users:manage', 'roles:manage'],
    },
  ]
  return items.filter((i) => auth.hasAnyPermission(...i.perms))
})
</script>

<template>
  <div class="space-y-6">
    <!-- Banner Identitas Instansi -->
    <div class="gov-topo-bg flex flex-wrap items-center justify-between gap-4 rounded-xl border border-[#1E3A5F] border-l-4 border-l-[#C89B3C] px-5 py-4 text-white shadow-sm">
      <div class="flex items-start gap-3.5">
        <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-[#C89B3C]/40 bg-[#132C4E] text-[#F3D78D]">
          <Landmark class="h-5 w-5" />
        </div>
        <div>
          <h2 class="text-sm font-extrabold tracking-wide text-white">
            Portal Operasional Data Geospasial Kota Langsa
          </h2>
          <p class="mt-0.5 text-xs text-slate-300">
            Studi Kasus 5 Gampong Sasaran (Sidodadi, Sidorejo, Pondok Pabrik, Pondok Keumuning, Sungai Pauh) · PKM FST Unsam
          </p>
        </div>
      </div>
      <span class="font-mono-tabular rounded-lg border border-white/15 bg-white/8 px-3 py-1.5 text-[11px] font-semibold text-[#F3D78D]">
        {{ store.allLayers.length }} Indikator Spasial Terdaftar
      </span>
    </div>

    <!-- Ringkasan Angka Sistem -->
    <div class="grid gap-3.5 sm:grid-cols-2 xl:grid-cols-4">
      <div class="gov-card border-t-3 border-t-[#0B1F3A] p-4">
        <div class="text-[11px] font-bold tracking-wide text-slate-500 uppercase">Gampong Sasaran</div>
        <div class="tabular-nums mt-1.5 text-2xl font-extrabold text-[#0B1F3A]">{{ store.gampongs.length }}</div>
        <div class="mt-1 text-xs text-slate-500">Kota Langsa (Aktif)</div>
      </div>

      <div class="gov-card border-t-3 border-t-[#C89B3C] p-4">
        <div class="text-[11px] font-bold tracking-wide text-slate-500 uppercase">Grup Kategori Legenda</div>
        <div class="tabular-nums mt-1.5 text-2xl font-extrabold text-[#0B1F3A]">
          {{ store.bootstrap?.layer_categories.length ?? 0 }}
        </div>
        <div class="mt-1 text-xs text-slate-500">Kategori utama &amp; sub-kategori</div>
      </div>

      <div class="gov-card border-t-3 border-t-[#0E5A8A] p-4">
        <div class="flex items-center justify-between">
          <span class="text-[11px] font-bold tracking-wide text-slate-500 uppercase">Indikator Spasial</span>
          <Layers class="h-4 w-4 text-[#0E5A8A]" />
        </div>
        <div class="tabular-nums mt-1.5 text-2xl font-extrabold text-[#0E5A8A]">{{ store.allLayers.length }}</div>
        <div class="font-mono-tabular mt-1.5 flex flex-wrap gap-1.5 text-[10px] font-bold text-slate-600">
          <span class="rounded border border-[#DCE4EE] bg-[#F8FAFC] px-1.5 py-0.5">Poligon: {{ geometryBreakdown.polygon }}</span>
          <span class="rounded border border-[#DCE4EE] bg-[#F8FAFC] px-1.5 py-0.5">Pinpoint: {{ geometryBreakdown.point }}</span>
          <span class="rounded border border-[#DCE4EE] bg-[#F8FAFC] px-1.5 py-0.5">Garis: {{ geometryBreakdown.line }}</span>
        </div>
      </div>

      <div class="gov-card border-t-3 border-t-teal-600 p-4">
        <div class="text-[11px] font-bold tracking-wide text-slate-500 uppercase">Evakuasi &amp; Infrastruktur</div>
        <div class="tabular-nums mt-1.5 text-2xl font-extrabold text-teal-700">
          {{ store.snapshots.length + store.infrastructurePlans.length }}
        </div>
        <div class="tabular-nums mt-1 text-xs text-slate-500">
          {{ store.snapshots.length }} snapshot · {{ store.infrastructurePlans.length }} rencana fisik
        </div>
      </div>
    </div>

    <!-- Menu Modul Kerja -->
    <div>
      <h2 class="mb-3 text-[11px] font-extrabold tracking-wider text-slate-500 uppercase">
        Modul Pengelolaan Data Terstruktur
      </h2>
      <div class="grid gap-3.5 md:grid-cols-2 xl:grid-cols-3">
        <RouterLink
          v-for="card in shortcuts"
          :key="card.to"
          :to="card.to"
          class="gov-card group flex flex-col justify-between p-4 transition hover:border-[#0E5A8A]/50 hover:shadow-md"
        >
          <div class="flex items-start gap-3">
            <div :class="['flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border', card.accent]">
              <component :is="card.icon" class="h-5 w-5" />
            </div>
            <div>
              <h3 class="text-sm font-extrabold text-[#0B1F3A] group-hover:text-[#0E5A8A]">
                {{ card.title }}
              </h3>
              <p class="mt-1 text-xs leading-relaxed text-slate-600">
                {{ card.desc }}
              </p>
            </div>
          </div>
          <div class="mt-4 flex items-center justify-end gap-1 text-xs font-bold text-[#0E5A8A]">
            <span>Buka Halaman</span>
            <ArrowRight class="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" />
          </div>
        </RouterLink>
      </div>
    </div>
  </div>
</template>
