<script setup lang="ts">
import {
  ArrowLeft,
  BarChart3,
  Building2,
  ChevronRight,
  FolderTree,
  Landmark,
  LayoutDashboard,
  LogOut,
  MapPinned,
  MoreHorizontal,
  PencilRuler,
  ShieldAlert,
  UserCog,
  Users,
} from 'lucide-vue-next'
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import MobileBottomSheet from '@/components/MobileBottomSheet.vue'
import { useAuthStore } from '@/stores/auth'
import { useDashboardStore } from '@/stores/dashboard'

const auth = useAuthStore()
const store = useDashboardStore()
const route = useRoute()
const router = useRouter()

const mobileMenuOpen = ref(false)

interface NavItem {
  name: string
  to: string
  label: string
  shortLabel: string
  description: string
  badgeClass: string
  icon: unknown
  perms?: string[]
}

interface NavSection {
  title: string
  items: NavItem[]
}

const navSections = computed<NavSection[]>(() => {
  const sections: NavSection[] = [
    {
      title: 'Utama',
      items: [
        {
          name: 'admin-overview',
          to: '/admin',
          label: 'Ringkasan',
          shortLabel: 'Ringkasan',
          description: 'Statistik sistem & pintasan',
          badgeClass: 'bg-sky-50 text-[#0E5A8A]',
          icon: LayoutDashboard,
          perms: [
            'gampong:write',
            'features:write',
            'layers:manage',
            'imports:run',
            'evacuation:write',
            'infrastructure:write',
            'users:manage',
            'roles:manage',
          ],
        },
      ],
    },
    {
      title: 'Geospasial & Indikator',
      items: [
        {
          name: 'admin-indicators',
          to: '/admin/indikator',
          label: 'Kategori & Indikator',
          shortLabel: 'Indikator',
          description: 'Hierarki legenda & tipe titik',
          badgeClass: 'bg-amber-50 text-amber-700',
          icon: FolderTree,
          perms: ['layers:manage'],
        },
        {
          name: 'admin-spatial',
          to: '/admin/peta-input',
          label: 'Studio Digitasi Peta',
          shortLabel: 'Digitasi',
          description: 'Poligon, pinpoint, garis',
          badgeClass: 'bg-blue-50 text-blue-700',
          icon: PencilRuler,
          perms: ['features:write', 'layers:manage', 'imports:run'],
        },
      ],
    },
    {
      title: 'Data Gampong & Program',
      items: [
        {
          name: 'admin-gampong',
          to: '/admin/gampong',
          label: 'Profil & Galeri Gampong',
          shortLabel: 'Gampong',
          description: 'Statistik & dokumentasi',
          badgeClass: 'bg-emerald-50 text-emerald-700',
          icon: MapPinned,
          perms: ['gampong:write'],
        },
        {
          name: 'admin-sdgs',
          to: '/admin/sdgs',
          label: 'Matriks SDGs Desa',
          shortLabel: 'SDGs',
          description: 'Skor 18 indikator bulanan',
          badgeClass: 'bg-indigo-50 text-indigo-700',
          icon: BarChart3,
          perms: ['gampong:write'],
        },
        {
          name: 'admin-evacuation',
          to: '/admin/evakuasi',
          label: 'Snapshot Evakuasi',
          shortLabel: 'Evakuasi',
          description: 'Rute aman ke Sidodadi',
          badgeClass: 'bg-rose-50 text-rose-700',
          icon: ShieldAlert,
          perms: ['evacuation:write'],
        },
        {
          name: 'admin-infrastructure',
          to: '/admin/infrastruktur',
          label: 'Rencana Infrastruktur',
          shortLabel: 'Program',
          description: 'Program pembangunan fisik',
          badgeClass: 'bg-orange-50 text-orange-700',
          icon: Building2,
          perms: ['infrastructure:write'],
        },
      ],
    },
    {
      title: 'Tata Kelola Akses',
      items: [
        {
          name: 'admin-users',
          to: '/admin/pengguna',
          label: 'Pengguna & RBAC',
          shortLabel: 'Akses',
          description: 'Akun & hak akses dinamis',
          badgeClass: 'bg-slate-100 text-slate-700',
          icon: Users,
          perms: ['users:manage', 'roles:manage'],
        },
        {
          name: 'admin-account',
          to: '/admin/akun',
          label: 'Pengaturan Akun',
          shortLabel: 'Akun',
          description: 'Profil, kata sandi & sesi',
          badgeClass: 'bg-teal-50 text-teal-700',
          icon: UserCog,
        },
      ],
    },
  ]

  return sections
    .map((sec) => ({
      title: sec.title,
      items: sec.items.filter((item) => !item.perms || auth.hasAnyPermission(...item.perms)),
    }))
    .filter((sec) => sec.items.length > 0)
})

const flatNavItems = computed(() => navSections.value.flatMap((sec) => sec.items))
const bottomQuickItems = computed(() => flatNavItems.value.slice(0, 4))

const pageTitle = computed(
  () => String(route.meta.title || 'Dashboard Petugas Kota Langsa'),
)

watch(
  () => route.fullPath,
  () => {
    mobileMenuOpen.value = false
  },
)

async function handleLogout() {
  mobileMenuOpen.value = false
  await auth.logout()
  await router.push({ name: 'public' })
}

onMounted(() => {
  if (!store.bootstrap) {
    void store.initDashboard()
  }
})
</script>

<template>
  <div class="flex min-h-screen bg-[#F4F7FA] text-slate-800">
    <!-- Sidebar Navigasi Civic Navy (Desktop >= lg) -->
    <aside
      class="hidden w-72 shrink-0 flex-col border-t-2 border-r border-t-[#C89B3C] border-r-[#1E3A5F] bg-[#0B1F3A] text-slate-100 lg:flex"
    >
      <div class="flex items-center justify-between border-b border-[#1E3A5F] px-4 py-4">
        <div class="flex items-center gap-2.5">
          <div class="flex h-9 w-9 items-center justify-center rounded-xl border border-[#C89B3C]/40 bg-[#132C4E] text-[#F3D78D] shadow-inner">
            <Landmark class="h-4.5 w-4.5" />
          </div>
          <div class="leading-tight">
            <div class="text-xs font-extrabold tracking-wide text-white uppercase">
              Studio Petugas
            </div>
            <div class="text-[11px] font-medium text-slate-300">
              Portal GIS Kota Langsa
            </div>
          </div>
        </div>
      </div>

      <nav class="flex-1 space-y-5 overflow-y-auto px-3 py-4">
        <div v-for="section in navSections" :key="section.title" class="space-y-1">
          <div class="px-3 pb-1 text-[10px] font-extrabold tracking-wider text-slate-400 uppercase">
            {{ section.title }}
          </div>

          <RouterLink
            v-for="item in section.items"
            :key="item.name"
            :to="item.to"
            :class="[
              'flex items-start gap-3 rounded-xl px-3 py-2.5 transition',
              route.name === item.name
                ? 'border-l-3 border-[#C89B3C] bg-[#132C4E] text-white shadow-sm'
                : 'border-l-3 border-transparent text-slate-300 hover:bg-white/7 hover:text-white',
            ]"
          >
            <component
              :is="item.icon"
              :class="[
                'mt-0.5 h-4 w-4 shrink-0',
                route.name === item.name ? 'text-[#F3D78D]' : 'text-slate-400',
              ]"
            />
            <div class="min-w-0">
              <div class="text-xs font-bold leading-tight">{{ item.label }}</div>
              <div
                :class="[
                  'mt-0.5 text-[10px] leading-snug',
                  route.name === item.name ? 'text-slate-200' : 'text-slate-400',
                ]"
              >
                {{ item.description }}
              </div>
            </div>
          </RouterLink>
        </div>
      </nav>

      <div class="space-y-2.5 border-t border-[#1E3A5F] bg-[#08172B] p-3.5">
        <RouterLink
          v-if="auth.user"
          to="/admin/akun"
          title="Pengaturan Akun Saya"
          class="block rounded-xl border border-[#1E3A5F] bg-[#132C4E]/75 px-3 py-2 text-[11px] transition hover:border-[#C89B3C]/60 hover:bg-[#1B3A63]"
        >
          <div class="font-bold text-white">{{ auth.user.name }}</div>
          <div class="mt-0.5 text-[10px] font-semibold text-[#F3D78D]">{{ auth.user.role.name }}</div>
        </RouterLink>

        <div class="flex gap-2">
          <RouterLink
            to="/"
            class="flex flex-1 items-center justify-center gap-1.5 rounded-xl border border-[#26456E] bg-[#132C4E] px-3 py-2 text-xs font-bold text-slate-100 transition hover:bg-[#1B3A63]"
          >
            <ArrowLeft class="h-3.5 w-3.5" />
            <span>Lihat Peta Live</span>
          </RouterLink>
          <button
            type="button"
            title="Keluar"
            class="flex items-center justify-center rounded-xl border border-red-400/30 bg-red-950/60 px-3 py-2 text-xs font-bold text-red-200 transition hover:bg-red-900"
            @click="handleLogout"
          >
            <LogOut class="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </aside>

    <!-- Konten Utama -->
    <div class="flex min-w-0 flex-1 flex-col">
      <header
        class="sticky top-0 z-30 flex h-[60px] items-center justify-between gap-3 border-b border-[#DCE4EE] bg-white px-4 shadow-2xs lg:px-7"
      >
        <div class="flex min-w-0 items-center gap-2.5">
          <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl border border-[#C89B3C]/40 bg-[#0B1F3A] text-[#F3D78D] lg:hidden">
            <Landmark class="h-4 w-4" />
          </div>
          <div class="min-w-0">
            <div class="hidden items-center gap-1 text-[10px] font-bold tracking-wide text-slate-400 uppercase sm:flex">
              <span>Dashboard Petugas</span>
              <ChevronRight class="h-3 w-3" />
              <span class="text-[#0E5A8A]">{{ pageTitle }}</span>
            </div>
            <h1 class="truncate text-sm font-extrabold text-[#0B1F3A] lg:text-base">
              {{ pageTitle }}
            </h1>
          </div>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <RouterLink
            v-if="auth.hasAnyPermission('features:write', 'layers:manage', 'imports:run') && route.name !== 'admin-spatial'"
            to="/admin/peta-input"
            class="gov-btn-primary px-2.5 py-1.5 text-xs sm:px-3.5 sm:py-2"
          >
            <PencilRuler class="h-3.5 w-3.5" />
            <span class="hidden sm:inline">Buka Studio Digitasi</span>
            <span class="sm:hidden">Digitasi</span>
          </RouterLink>
          <RouterLink
            v-if="auth.user"
            to="/admin/akun"
            title="Pengaturan Akun"
            class="flex h-8 w-8 items-center justify-center rounded-full border border-[#DCE4EE] bg-[#F4F7FA] text-[#0B1F3A] lg:hidden"
          >
            <UserCog class="h-4 w-4" />
          </RouterLink>
        </div>
      </header>

      <main class="flex-1 pb-24 lg:pb-0">
        <div class="mx-auto max-w-[1440px] p-4 lg:p-7">
          <RouterView />
        </div>
      </main>
    </div>

    <!-- Bottom Navigation Bar Mobile (< lg) -->
    <nav
      aria-label="Navigasi bawah dashboard petugas"
      class="fixed inset-x-0 bottom-0 z-40 flex items-stretch border-t border-[#DCE4EE] bg-white/95 pt-1.5 shadow-[0_-4px_18px_rgba(11,31,58,0.08)] backdrop-blur-md safe-area-bottom lg:hidden"
    >
      <RouterLink
        v-for="item in bottomQuickItems"
        :key="item.name"
        :to="item.to"
        :class="[
          'flex min-w-0 flex-1 flex-col items-center justify-center gap-1 px-1 py-1 text-[10px] font-bold transition',
          route.name === item.name && !mobileMenuOpen
            ? 'text-[#0E5A8A]'
            : 'text-slate-500 hover:text-[#0B1F3A]',
        ]"
      >
        <div
          :class="[
            'flex h-7 w-10 items-center justify-center rounded-full transition',
            route.name === item.name && !mobileMenuOpen ? 'bg-[#0E5A8A]/12 text-[#0E5A8A]' : '',
          ]"
        >
          <component :is="item.icon" class="h-4.5 w-4.5" />
        </div>
        <span class="max-w-full truncate leading-none">{{ item.shortLabel }}</span>
      </RouterLink>

      <button
        type="button"
        :class="[
          'flex min-w-0 flex-1 flex-col items-center justify-center gap-1 px-1 py-1 text-[10px] font-bold transition',
          mobileMenuOpen ? 'text-[#0E5A8A]' : 'text-slate-500 hover:text-[#0B1F3A]',
        ]"
        @click="mobileMenuOpen = true"
      >
        <div
          :class="[
            'flex h-7 w-10 items-center justify-center rounded-full transition',
            mobileMenuOpen ? 'bg-[#0E5A8A]/12 text-[#0E5A8A]' : '',
          ]"
        >
          <MoreHorizontal class="h-4.5 w-4.5" />
        </div>
        <span class="max-w-full truncate leading-none">Lainnya</span>
      </button>
    </nav>

    <!-- Bottom Sheet Drawer Menu Aplikasi Mobile (< lg) -->
    <MobileBottomSheet
      :open="mobileMenuOpen"
      title="Menu Aplikasi"
      :subtitle="auth.user ? `${auth.user.name} • ${auth.user.role.name}` : 'Dashboard Petugas Kota Langsa'"
      @close="mobileMenuOpen = false"
    >
      <div class="space-y-5 px-4 py-4">
        <div v-for="section in navSections" :key="section.title" class="space-y-2">
          <div class="px-1 text-[10px] font-extrabold tracking-wider text-slate-400 uppercase">
            {{ section.title }}
          </div>
          <div class="divide-y divide-[#EEF2F7] overflow-hidden rounded-2xl border border-[#DCE4EE] bg-white">
            <RouterLink
              v-for="item in section.items"
              :key="item.name"
              :to="item.to"
              :class="[
                'flex items-center gap-3 px-3.5 py-3 transition',
                route.name === item.name ? 'bg-[#F0F7FC]' : 'hover:bg-[#F8FAFC]',
              ]"
              @click="mobileMenuOpen = false"
            >
              <div
                :class="[
                  'flex h-10 w-10 shrink-0 items-center justify-center rounded-xl',
                  item.badgeClass,
                ]"
              >
                <component :is="item.icon" class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <span class="truncate text-sm font-bold text-[#0F172A]">{{ item.label }}</span>
                  <span
                    v-if="route.name === item.name"
                    class="rounded-full bg-[#0E5A8A] px-2 py-0.5 text-[9px] font-bold text-white"
                  >
                    Aktif
                  </span>
                </div>
                <p class="mt-0.5 truncate text-xs text-slate-500">{{ item.description }}</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-slate-400" />
            </RouterLink>
          </div>
        </div>

        <div class="space-y-2">
          <div class="px-1 text-[10px] font-extrabold tracking-wider text-slate-400 uppercase">
            Tindakan & Navigasi
          </div>
          <div class="divide-y divide-[#EEF2F7] overflow-hidden rounded-2xl border border-[#DCE4EE] bg-white">
            <RouterLink
              to="/"
              class="flex items-center gap-3 px-3.5 py-3 transition hover:bg-[#F8FAFC]"
              @click="mobileMenuOpen = false"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-slate-100 text-[#0B1F3A]">
                <ArrowLeft class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-[#0F172A]">Lihat Peta Live</div>
                <p class="mt-0.5 text-xs text-slate-500">Kembali ke peta interaktif Kota Langsa</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-slate-400" />
            </RouterLink>

            <button
              type="button"
              class="flex w-full items-center gap-3 px-3.5 py-3 text-left transition hover:bg-red-50/70"
              @click="handleLogout"
            >
              <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-red-50 text-red-600">
                <LogOut class="h-4.5 w-4.5" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold text-red-700">Keluar</div>
                <p class="mt-0.5 text-xs text-slate-500">Akhiri sesi login perangkat ini</p>
              </div>
              <ChevronRight class="h-4 w-4 shrink-0 text-red-300" />
            </button>
          </div>
        </div>
      </div>
    </MobileBottomSheet>
  </div>
</template>
