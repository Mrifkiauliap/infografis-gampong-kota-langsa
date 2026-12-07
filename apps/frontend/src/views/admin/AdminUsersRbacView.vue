<script setup lang="ts">
import { KeyRound, Pencil, Plus, Shield, Trash2 } from 'lucide-vue-next'
import { onMounted, reactive, ref } from 'vue'
import { api } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import type { PermissionGroup, RoleSummary, UserAccount } from '@/types/api'

const auth = useAuthStore()

const users = ref<UserAccount[]>([])
const roles = ref<RoleSummary[]>([])
const permissionGroups = ref<PermissionGroup[]>([])
const saving = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

const userForm = reactive({
  id: null as number | null,
  name: '',
  email: '',
  password: '',
  role_id: 0,
  is_active: true,
})

const resetPasswordTarget = ref<UserAccount | null>(null)
const newPassword = ref('')

const roleForm = reactive({
  id: null as number | null,
  name: '',
  slug: '',
  description: '',
  permission_codes: [] as string[],
})

async function loadData() {
  errorMessage.value = ''
  try {
    const [us, rs, pgs] = await Promise.all([
      auth.hasPermission('users:manage') ? api.listUsers() : Promise.resolve([]),
      api.listRoles(),
      api.listPermissions(),
    ])
    users.value = us
    roles.value = rs
    permissionGroups.value = pgs
    if (!userForm.role_id && rs[0]) {
      userForm.role_id = rs[0].id
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal memuat pengguna & RBAC'
  }
}

function resetUserForm() {
  userForm.id = null
  userForm.name = ''
  userForm.email = ''
  userForm.password = ''
  userForm.role_id = roles.value[0]?.id ?? 0
  userForm.is_active = true
}

function editUser(u: UserAccount) {
  userForm.id = u.id
  userForm.name = u.name
  userForm.email = u.email
  userForm.password = ''
  userForm.role_id = u.role.id
  userForm.is_active = u.is_active
}

async function saveUser() {
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    if (userForm.id) {
      await api.updateUser(userForm.id, {
        name: userForm.name.trim(),
        role_id: Number(userForm.role_id),
        is_active: userForm.is_active,
      })
      successMessage.value = 'Data pengguna diperbarui'
    } else {
      await api.createUser({
        name: userForm.name.trim(),
        email: userForm.email.trim(),
        password: userForm.password,
        role_id: Number(userForm.role_id),
      })
      successMessage.value = 'Akun pengguna baru ditambahkan'
    }
    resetUserForm()
    await loadData()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan pengguna'
  } finally {
    saving.value = false
  }
}

async function submitResetPassword() {
  if (!resetPasswordTarget.value || !newPassword.value) return
  saving.value = true
  errorMessage.value = ''
  try {
    await api.resetUserPassword(resetPasswordTarget.value.id, newPassword.value)
    successMessage.value = `Password untuk ${resetPasswordTarget.value.name} direset`
    resetPasswordTarget.value = null
    newPassword.value = ''
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal mereset password'
  } finally {
    saving.value = false
  }
}

function resetRoleForm() {
  roleForm.id = null
  roleForm.name = ''
  roleForm.slug = ''
  roleForm.description = ''
  roleForm.permission_codes = []
}

async function editRole(r: RoleSummary) {
  try {
    const full = await api.getRole(r.id)
    roleForm.id = full.id
    roleForm.name = full.name
    roleForm.slug = full.slug
    roleForm.description = full.description || ''
    roleForm.permission_codes = [...(full.permission_codes || [])]
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal memuat detail peran'
  }
}

function togglePerm(code: string) {
  const idx = roleForm.permission_codes.indexOf(code)
  if (idx >= 0) {
    roleForm.permission_codes.splice(idx, 1)
  } else {
    roleForm.permission_codes.push(code)
  }
}

async function saveRole() {
  saving.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    if (roleForm.id) {
      await api.updateRole(roleForm.id, {
        name: roleForm.name.trim(),
        description: roleForm.description.trim(),
        permission_codes: roleForm.permission_codes,
      })
      successMessage.value = 'Peran & permission RBAC diperbarui'
    } else {
      await api.createRole({
        name: roleForm.name.trim(),
        slug: roleForm.slug.trim() || undefined,
        description: roleForm.description.trim(),
        permission_codes: roleForm.permission_codes,
      })
      successMessage.value = 'Peran RBAC baru dibuat'
    }
    resetRoleForm()
    await loadData()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menyimpan peran'
  } finally {
    saving.value = false
  }
}

async function removeRole(r: RoleSummary) {
  if (!window.confirm(`Hapus peran "${r.name}"?`)) return
  errorMessage.value = ''
  try {
    await api.deleteRole(r.id)
    await loadData()
    successMessage.value = `Peran "${r.name}" dihapus`
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Gagal menghapus peran'
  }
}

onMounted(loadData)
</script>

<template>
  <div class="space-y-6">
    <div v-if="errorMessage" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs font-bold text-red-700">
      {{ errorMessage }}
    </div>
    <div v-if="successMessage" class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-bold text-emerald-700">
      {{ successMessage }}
    </div>

    <!-- Manajemen Pengguna -->
    <div v-if="auth.hasPermission('users:manage')" class="grid gap-5 lg:grid-cols-12">
      <section class="gov-card p-5 lg:col-span-5">
        <div class="mb-3 flex items-center justify-between border-b border-[#DCE4EE] pb-2.5">
          <h2 class="text-sm font-extrabold text-[#0B1F3A]">
            {{ userForm.id ? 'Edit Akun Petugas' : 'Tambah Akun Petugas' }}
          </h2>
          <button v-if="userForm.id" type="button" class="gov-btn-secondary px-2 py-1 text-xs" @click="resetUserForm">
            <Plus class="h-3 w-3" />
            <span>Baru</span>
          </button>
        </div>

        <form class="space-y-3 text-xs" @submit.prevent="saveUser">
          <div>
            <label class="gov-label">Nama Lengkap *</label>
            <input v-model="userForm.name" required class="gov-input" />
          </div>
          <div v-if="!userForm.id">
            <label class="gov-label">Email *</label>
            <input v-model="userForm.email" type="email" required class="gov-input" />
          </div>
          <div v-if="!userForm.id">
            <label class="gov-label">Password Awal *</label>
            <input v-model="userForm.password" type="password" required minlength="8" class="gov-input" />
          </div>
          <div>
            <label class="gov-label">Peran (Role) *</label>
            <select v-model.number="userForm.role_id" required class="gov-select">
              <option v-for="r in roles" :key="r.id" :value="r.id">{{ r.name }}</option>
            </select>
          </div>
          <label v-if="userForm.id" class="flex items-center gap-2 font-bold text-slate-700">
            <input v-model="userForm.is_active" type="checkbox" class="rounded border-slate-300 accent-[#0E5A8A]" />
            <span>Akun Aktif</span>
          </label>
          <div class="flex justify-end pt-1">
            <button type="submit" :disabled="saving" class="gov-btn-primary">
              {{ userForm.id ? 'Simpan Perubahan' : 'Buat Akun' }}
            </button>
          </div>
        </form>

        <div v-if="resetPasswordTarget" class="mt-4 space-y-2 rounded-xl border border-amber-200 bg-amber-50 p-3.5 text-xs">
          <div class="font-bold text-amber-900">Reset Password: {{ resetPasswordTarget.name }}</div>
          <input v-model="newPassword" type="password" minlength="8" placeholder="Password baru min. 8 karakter" class="gov-input border-amber-300" />
          <div class="flex justify-end gap-2">
            <button type="button" class="gov-btn-secondary px-2.5 py-1" @click="resetPasswordTarget = null">Batal</button>
            <button type="button" class="rounded-lg bg-amber-600 px-3 py-1.5 font-bold text-white hover:bg-amber-700" @click="submitResetPassword">Simpan Password</button>
          </div>
        </div>
      </section>

      <section class="gov-card p-5 lg:col-span-7">
        <h2 class="mb-3 text-sm font-extrabold text-[#0B1F3A]">Daftar Pengguna ({{ users.length }})</h2>
        <div class="overflow-x-auto rounded-xl border border-[#DCE4EE]">
          <table class="gov-table">
            <thead>
              <tr>
                <th>Nama / Email</th>
                <th>Peran</th>
                <th>Status</th>
                <th class="text-right">Aksi</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="u in users" :key="u.id">
                <td>
                  <div class="font-bold text-[#0B1F3A]">{{ u.name }}</div>
                  <div class="text-[11px] text-slate-500">{{ u.email }}</div>
                </td>
                <td class="font-semibold text-slate-700">{{ u.role.name }}</td>
                <td>
                  <span :class="['rounded-full border px-2.5 py-0.5 text-[10px] font-bold', u.is_active ? 'border-emerald-200 bg-emerald-50 text-emerald-700' : 'border-red-200 bg-red-50 text-red-700']">
                    {{ u.is_active ? 'Aktif' : 'Nonaktif' }}
                  </span>
                </td>
                <td class="text-right">
                  <div class="inline-flex gap-1.5">
                    <button type="button" title="Edit user" class="gov-btn-secondary p-1.5" @click="editUser(u)">
                      <Pencil class="h-3.5 w-3.5" />
                    </button>
                    <button type="button" title="Reset password" class="rounded-lg border border-amber-200 bg-amber-50 p-1.5 text-amber-800 hover:bg-amber-100" @click="resetPasswordTarget = u">
                      <KeyRound class="h-3.5 w-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>

    <!-- Manajemen Peran & RBAC Dinamis -->
    <div v-if="auth.hasPermission('roles:manage')" class="grid gap-5 lg:grid-cols-12">
      <section class="gov-card p-5 lg:col-span-5">
        <div class="mb-3 flex items-center justify-between border-b border-[#DCE4EE] pb-2.5">
          <div class="flex items-center gap-2">
            <Shield class="h-4 w-4 text-[#0E5A8A]" />
            <h2 class="text-sm font-extrabold text-[#0B1F3A]">Peran RBAC ({{ roles.length }})</h2>
          </div>
          <button type="button" class="gov-btn-secondary px-2.5 py-1 text-xs" @click="resetRoleForm">
            <Plus class="h-3 w-3" />
            <span>Peran Baru</span>
          </button>
        </div>

        <div class="space-y-2 text-xs">
          <div v-for="r in roles" :key="r.id" class="flex items-center justify-between rounded-xl border border-[#DCE4EE] bg-[#F8FAFC] p-3">
            <div>
              <div class="font-extrabold text-[#0B1F3A]">{{ r.name }}</div>
              <div class="text-[11px] text-slate-500">{{ r.description || r.slug }}</div>
            </div>
            <div class="flex gap-1.5">
              <button type="button" class="gov-btn-secondary p-1.5" @click="editRole(r)">
                <Pencil class="h-3.5 w-3.5" />
              </button>
              <button v-if="!r.is_system" type="button" class="gov-btn-danger p-1.5" @click="removeRole(r)">
                <Trash2 class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        </div>
      </section>

      <section class="gov-card p-5 lg:col-span-7">
        <h2 class="mb-3 border-b border-[#DCE4EE] pb-2.5 text-sm font-extrabold text-[#0B1F3A]">
          {{ roleForm.id ? `Edit Peran: ${roleForm.name}` : 'Buat Peran Dinamis Baru' }}
        </h2>

        <form class="space-y-3 text-xs" @submit.prevent="saveRole">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Nama Peran *</label>
              <input v-model="roleForm.name" required class="gov-input" />
            </div>
            <div>
              <label class="gov-label">Slug (Opsional)</label>
              <input v-model="roleForm.slug" :disabled="Boolean(roleForm.id)" class="gov-input font-mono-tabular disabled:bg-slate-100" />
            </div>
          </div>
          <div>
            <label class="gov-label">Deskripsi Peran</label>
            <input v-model="roleForm.description" class="gov-input" />
          </div>

          <div class="space-y-2.5 pt-1">
            <div class="gov-label">Daftar Hak Akses (Permissions)</div>
            <div v-for="pg in permissionGroups" :key="pg.group_name" class="rounded-xl border border-[#DCE4EE] bg-[#F8FAFC] p-3.5">
              <div class="mb-1.5 text-[11px] font-extrabold text-[#0B1F3A] uppercase">{{ pg.group_name }}</div>
              <div class="grid gap-1.5 sm:grid-cols-2">
                <label v-for="p in pg.permissions" :key="p.code" class="flex cursor-pointer items-center gap-2 text-xs">
                  <input
                    type="checkbox"
                    :checked="roleForm.permission_codes.includes(p.code)"
                    class="rounded border-slate-300 accent-[#0E5A8A]"
                    @change="togglePerm(p.code)"
                  />
                  <span class="font-semibold text-slate-800">{{ p.name }}</span>
                  <span class="font-mono-tabular text-[10px] text-slate-400">({{ p.code }})</span>
                </label>
              </div>
            </div>
          </div>

          <div class="flex justify-end pt-2">
            <button type="submit" :disabled="saving" class="gov-btn-navy">
              {{ roleForm.id ? 'Simpan Peran' : 'Buat Peran Baru' }}
            </button>
          </div>
        </form>
      </section>
    </div>
  </div>
</template>
