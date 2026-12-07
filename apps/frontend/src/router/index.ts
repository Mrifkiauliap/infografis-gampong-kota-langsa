import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import DashboardView from '@/views/DashboardView.vue'
import LoginView from '@/views/LoginView.vue'
import AdminLayout from '@/views/admin/AdminLayout.vue'
import AdminOverviewView from '@/views/admin/AdminOverviewView.vue'
import AdminIndicatorsView from '@/views/admin/AdminIndicatorsView.vue'
import AdminSpatialInputView from '@/views/admin/AdminSpatialInputView.vue'
import AdminGampongView from '@/views/admin/AdminGampongView.vue'
import AdminSdgsView from '@/views/admin/AdminSdgsView.vue'
import AdminEvacuationView from '@/views/admin/AdminEvacuationView.vue'
import AdminInfrastructureView from '@/views/admin/AdminInfrastructureView.vue'
import AdminUsersRbacView from '@/views/admin/AdminUsersRbacView.vue'
import AdminAccountView from '@/views/admin/AdminAccountView.vue'

const STAFF_ANY_PERMISSIONS = [
  'gampong:write',
  'features:write',
  'layers:manage',
  'imports:run',
  'evacuation:write',
  'infrastructure:write',
  'users:manage',
  'roles:manage',
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'dashboard',
      component: DashboardView,
      meta: { requiresAuth: true },
    },
    {
      path: '/public',
      name: 'public',
      component: DashboardView,
      meta: { publicViewer: true },
    },
    {
      path: '/login',
      name: 'login',
      component: LoginView,
      meta: { guestOnly: true },
    },
    {
      path: '/admin',
      component: AdminLayout,
      meta: {
        requiresAuth: true,
      },
      children: [
        {
          path: '',
          name: 'admin-overview',
          component: AdminOverviewView,
          meta: {
            title: 'Ringkasan Operasional',
            anyPermission: STAFF_ANY_PERMISSIONS,
          },
        },
        {
          path: 'akun',
          name: 'admin-account',
          component: AdminAccountView,
          meta: {
            title: 'Pengaturan Akun',
          },
        },
        {
          path: 'indikator',
          name: 'admin-indicators',
          component: AdminIndicatorsView,
          meta: {
            title: 'Hierarki Kategori & Indikator Kustom',
            anyPermission: ['layers:manage'],
          },
        },
        {
          path: 'peta-input',
          name: 'admin-spatial',
          component: AdminSpatialInputView,
          meta: {
            title: 'Studio Digitasi Peta Kota Langsa',
            anyPermission: ['features:write', 'layers:manage', 'imports:run'],
          },
        },
        {
          path: 'gampong',
          name: 'admin-gampong',
          component: AdminGampongView,
          meta: {
            title: 'Profil, Statistik & Galeri Gampong',
            anyPermission: ['gampong:write'],
          },
        },
        {
          path: 'sdgs',
          name: 'admin-sdgs',
          component: AdminSdgsView,
          meta: {
            title: 'Matriks SDGs Desa Bulanan',
            anyPermission: ['gampong:write'],
          },
        },
        {
          path: 'evakuasi',
          name: 'admin-evacuation',
          component: AdminEvacuationView,
          meta: {
            title: 'Snapshot Evakuasi & Rute Aman',
            anyPermission: ['evacuation:write'],
          },
        },
        {
          path: 'infrastruktur',
          name: 'admin-infrastructure',
          component: AdminInfrastructureView,
          meta: {
            title: 'Rencana Pembangunan Infrastruktur',
            anyPermission: ['infrastructure:write'],
          },
        },
        {
          path: 'pengguna',
          name: 'admin-users',
          component: AdminUsersRbacView,
          meta: {
            title: 'Manajemen Pengguna & Peran RBAC',
            anyPermission: ['users:manage', 'roles:manage'],
          },
        },
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/public',
    },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.initialized) {
    await auth.hydrateSession()
  }
  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: 'public' }
  }
  if (to.meta.guestOnly && auth.isAuthenticated) {
    return { name: 'dashboard' }
  }
  for (const record of to.matched) {
    const perms = record.meta.anyPermission as string[] | undefined
    if (perms && perms.length > 0 && !auth.hasAnyPermission(...perms)) {
      return auth.isAuthenticated ? { name: 'dashboard' } : { name: 'public' }
    }
  }
  return true
})

export default router
