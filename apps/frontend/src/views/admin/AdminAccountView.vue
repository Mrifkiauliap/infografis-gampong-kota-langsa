<script setup lang="ts">
import { KeyRound, LogOut, Mail, ShieldCheck, User, UserCog } from 'lucide-vue-next'
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

const savingProfile = ref(false)
const profileError = ref('')
const profileSuccess = ref('')

const savingPassword = ref(false)
const passwordError = ref('')

const revokingSessions = ref(false)
const sessionError = ref('')

const profileForm = reactive({
  name: '',
  email: '',
})

const passwordForm = reactive({
  current_password: '',
  new_password: '',
  confirm_password: '',
})

function syncProfileForm() {
  if (!auth.user) return
  profileForm.name = auth.user.name
  profileForm.email = auth.user.email
}

async function handleSaveProfile() {
  profileError.value = ''
  profileSuccess.value = ''
  savingProfile.value = true
  try {
    await auth.updateProfile({
      name: profileForm.name.trim(),
      email: profileForm.email.trim(),
    })
    syncProfileForm()
    profileSuccess.value = 'Nama dan alamat email akun berhasil diperbarui.'
  } catch (err) {
    profileError.value = err instanceof Error ? err.message : 'Gagal memperbarui profil akun'
  } finally {
    savingProfile.value = false
  }
}

async function handleChangePassword() {
  passwordError.value = ''
  if (passwordForm.new_password.length < 8) {
    passwordError.value = 'Kata sandi baru minimal 8 karakter.'
    return
  }
  if (passwordForm.new_password !== passwordForm.confirm_password) {
    passwordError.value = 'Konfirmasi kata sandi baru tidak cocok.'
    return
  }

  savingPassword.value = true
  try {
    await auth.changePassword({
      current_password: passwordForm.current_password,
      new_password: passwordForm.new_password,
    })
    await router.push({ name: 'login' })
  } catch (err) {
    passwordError.value = err instanceof Error ? err.message : 'Gagal mengubah kata sandi'
  } finally {
    savingPassword.value = false
  }
}

async function handleLogoutAllDevices() {
  if (!window.confirm('Keluar dari seluruh perangkat dan cabut semua sesi token aktif?')) return
  sessionError.value = ''
  revokingSessions.value = true
  try {
    await auth.logoutAllDevices()
    await router.push({ name: 'login' })
  } catch (err) {
    sessionError.value = err instanceof Error ? err.message : 'Gagal mencabut semua sesi'
  } finally {
    revokingSessions.value = false
  }
}

onMounted(syncProfileForm)
</script>

<template>
  <div class="space-y-5">
    <!-- Ringkasan Identitas & Hak Akses Akun -->
    <section
      v-if="auth.user"
      class="gov-card border-t-3 border-t-[#0B1F3A] p-5"
    >
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="flex items-start gap-3.5">
          <div class="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-[#0B1F3A] text-[#F3D78D] ring-2 ring-[#C89B3C]/30">
            <UserCog class="h-6 w-6" />
          </div>
          <div>
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="text-base font-extrabold text-[#0B1F3A]">{{ auth.user.name }}</h2>
              <span class="rounded-full border border-[#C89B3C]/40 bg-[#FFFBEB] px-2.5 py-0.5 text-[11px] font-extrabold text-[#855B0A]">
                {{ auth.user.role.name }}
              </span>
            </div>
            <p class="font-mono-tabular mt-0.5 text-xs text-slate-600">{{ auth.user.email }}</p>
            <p v-if="auth.user.role.description" class="mt-1 text-xs text-slate-500">
              {{ auth.user.role.description }}
            </p>
          </div>
        </div>

        <span class="font-mono-tabular rounded-lg border border-[#DCE4EE] bg-[#F8FAFC] px-3 py-1 text-[11px] font-bold text-[#0E5A8A]">
          {{ auth.permissions.length }} Izin Aktif
        </span>
      </div>

      <div class="mt-4 border-t border-[#DCE4EE] pt-3.5">
        <div class="mb-2 flex items-center gap-1.5 text-[11px] font-extrabold tracking-wide text-slate-500 uppercase">
          <ShieldCheck class="h-3.5 w-3.5 text-[#0E5A8A]" />
          <span>Hak Akses (Permissions) Peran Ini</span>
        </div>
        <div class="flex flex-wrap gap-1.5">
          <span
            v-for="perm in auth.permissions"
            :key="perm"
            class="font-mono-tabular rounded-md border border-[#DCE4EE] bg-[#F8FAFC] px-2 py-0.5 text-[10px] font-bold text-[#0B1F3A]"
          >
            {{ perm }}
          </span>
        </div>
      </div>
    </section>

    <div class="grid gap-5 lg:grid-cols-2">
      <!-- Form Edit Profil Akun Sendiri -->
      <section class="gov-card p-5">
        <div class="mb-4 flex items-center gap-2 border-b border-[#DCE4EE] pb-3">
          <User class="h-4 w-4 text-[#0E5A8A]" />
          <h3 class="text-sm font-extrabold text-[#0B1F3A]">Ubah Profil Akun</h3>
        </div>

        <form class="space-y-3.5 text-xs" @submit.prevent="handleSaveProfile">
          <div>
            <label class="gov-label">Nama Lengkap *</label>
            <div class="relative">
              <User class="pointer-events-none absolute top-2.5 left-3 h-4 w-4 text-slate-400" />
              <input
                v-model="profileForm.name"
                type="text"
                required
                maxlength="120"
                class="gov-input pl-9"
              />
            </div>
          </div>

          <div>
            <label class="gov-label">Alamat Email *</label>
            <div class="relative">
              <Mail class="pointer-events-none absolute top-2.5 left-3 h-4 w-4 text-slate-400" />
              <input
                v-model="profileForm.email"
                type="email"
                required
                maxlength="191"
                class="gov-input pl-9"
              />
            </div>
          </div>

          <div
            v-if="profileError"
            class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 font-bold text-red-700"
          >
            {{ profileError }}
          </div>
          <div
            v-if="profileSuccess"
            class="rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-2 font-bold text-emerald-700"
          >
            {{ profileSuccess }}
          </div>

          <div class="flex justify-end pt-1">
            <button type="submit" :disabled="savingProfile" class="gov-btn-primary">
              {{ savingProfile ? 'Menyimpan...' : 'Simpan Profil Akun' }}
            </button>
          </div>
        </form>
      </section>

      <!-- Form Ubah Kata Sandi -->
      <section class="gov-card p-5">
        <div class="mb-4 flex items-center gap-2 border-b border-[#DCE4EE] pb-3">
          <KeyRound class="h-4 w-4 text-[#0E5A8A]" />
          <h3 class="text-sm font-extrabold text-[#0B1F3A]">Ubah Kata Sandi</h3>
        </div>

        <form class="space-y-3.5 text-xs" @submit.prevent="handleChangePassword">
          <p class="rounded-lg border border-amber-200 bg-amber-50/70 px-3 py-2 text-[11px] text-amber-900">
            Mengubah kata sandi otomatis mengakhiri seluruh sesi login aktif di perangkat lain, dan Anda akan diminta masuk ulang.
          </p>

          <div>
            <label class="gov-label">Kata Sandi Saat Ini *</label>
            <input
              v-model="passwordForm.current_password"
              type="password"
              required
              autocomplete="current-password"
              class="gov-input"
            />
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="gov-label">Kata Sandi Baru (Min. 8) *</label>
              <input
                v-model="passwordForm.new_password"
                type="password"
                required
                minlength="8"
                autocomplete="new-password"
                class="gov-input"
              />
            </div>
            <div>
              <label class="gov-label">Ulangi Kata Sandi Baru *</label>
              <input
                v-model="passwordForm.confirm_password"
                type="password"
                required
                minlength="8"
                autocomplete="new-password"
                class="gov-input"
              />
            </div>
          </div>

          <div
            v-if="passwordError"
            class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 font-bold text-red-700"
          >
            {{ passwordError }}
          </div>

          <div class="flex justify-end pt-1">
            <button type="submit" :disabled="savingPassword" class="gov-btn-navy">
              {{ savingPassword ? 'Memperbarui...' : 'Perbarui Kata Sandi' }}
            </button>
          </div>
        </form>
      </section>
    </div>

    <!-- Keamanan Sesi -->
    <section class="gov-card flex flex-wrap items-center justify-between gap-4 border-l-4 border-l-red-500 p-5">
      <div>
        <h3 class="text-sm font-extrabold text-[#0B1F3A]">Keamanan Sesi &amp; Perangkat</h3>
        <p class="mt-0.5 text-xs text-slate-600">
          Cabut seluruh access token dan refresh token aktif bila akun pernah digunakan di perangkat umum.
        </p>
        <p v-if="sessionError" class="mt-1 text-xs font-bold text-red-700">{{ sessionError }}</p>
      </div>
      <button
        type="button"
        :disabled="revokingSessions"
        class="gov-btn-danger"
        @click="handleLogoutAllDevices"
      >
        <LogOut class="h-3.5 w-3.5" />
        <span>{{ revokingSessions ? 'Memproses...' : 'Keluar dari Semua Perangkat' }}</span>
      </button>
    </section>
  </div>
</template>
