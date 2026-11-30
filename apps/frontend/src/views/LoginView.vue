<script setup lang="ts">
import { Lock, Mail, MapPin } from 'lucide-vue-next'
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

const email = ref('')
const password = ref('')
const errorMessage = ref('')

async function handleSubmit() {
  errorMessage.value = ''
  try {
    await auth.login(email.value.trim(), password.value)
    await router.push({ name: 'dashboard' })
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Email atau kata sandi salah'
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-slate-900 p-4">
    <div class="w-full max-w-md overflow-hidden rounded-2xl border border-slate-800 bg-white shadow-2xl">
      <div class="bg-slate-900 px-6 py-6 text-white">
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-sky-600 text-white shadow">
            <MapPin class="h-5 w-5" />
          </div>
          <div>
            <h1 class="text-base font-extrabold tracking-wide">
              INFOGRAFIS 5 GAMPONG KOTA LANGSA
            </h1>
            <p class="text-xs text-sky-300">
              Sistem Informasi Geospasial · PKM FST Universitas Samudra
            </p>
          </div>
        </div>
      </div>

      <form class="space-y-4 p-6 text-sm" @submit.prevent="handleSubmit">
        <p class="text-xs leading-relaxed text-slate-600">
          Masuk dengan akun terverifikasi untuk mengakses peta interaktif 5 gampong, rekap data bulanan SDGs, serta snapshot lokasi evakuasi.
        </p>

        <div>
          <label class="mb-1 block text-xs font-bold text-slate-700">Email</label>
          <div class="relative">
            <Mail class="pointer-events-none absolute top-2.5 left-3 h-4 w-4 text-slate-400" />
            <input
              v-model="email"
              type="email"
              required
              autocomplete="email"
              placeholder="nama@unsam.ac.id"
              class="w-full rounded-xl border border-slate-300 py-2 pr-3 pl-9 text-sm focus:border-sky-500 focus:outline-none"
            />
          </div>
        </div>

        <div>
          <label class="mb-1 block text-xs font-bold text-slate-700">Kata Sandi</label>
          <div class="relative">
            <Lock class="pointer-events-none absolute top-2.5 left-3 h-4 w-4 text-slate-400" />
            <input
              v-model="password"
              type="password"
              required
              autocomplete="current-password"
              placeholder="••••••••"
              class="w-full rounded-xl border border-slate-300 py-2 pr-3 pl-9 text-sm focus:border-sky-500 focus:outline-none"
            />
          </div>
        </div>

        <div
          v-if="errorMessage"
          class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-xs font-bold text-red-700"
        >
          {{ errorMessage }}
        </div>

        <button
          type="submit"
          :disabled="auth.loading"
          class="w-full rounded-xl bg-sky-700 py-2.5 text-sm font-extrabold text-white shadow transition hover:bg-sky-800 disabled:opacity-50"
        >
          {{ auth.loading ? 'Memverifikasi...' : 'Masuk ke Dasbor Peta' }}
        </button>

        <div class="pt-1 text-center">
          <router-link
            to="/public"
            class="text-xs font-bold text-sky-700 hover:underline"
          >
            ← Buka Halaman Publik (Viewer Tanpa Login)
          </router-link>
        </div>
      </form>
    </div>
  </div>
</template>
