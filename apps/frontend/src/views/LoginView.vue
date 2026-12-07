<script setup lang="ts">
import {
  ArrowRight,
  Globe,
  Landmark,
  Layers,
  Lock,
  Mail,
  MapPinned,
  ShieldCheck,
} from 'lucide-vue-next'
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
  <div class="grid min-h-screen bg-[#F4F7FA] lg:grid-cols-12">
    <!-- Kolom Kiri: Identitas Instansi & Kapabilitas Sistem -->
    <section
      class="gov-topo-bg relative flex flex-col justify-between border-t-4 border-[#C89B3C] px-7 py-10 text-white lg:col-span-7 lg:border-t-0 lg:border-l-4 lg:px-14 lg:py-12"
    >
      <div class="space-y-8">
        <div class="inline-flex items-center gap-2.5 rounded-full border border-[#C89B3C]/40 bg-[#132C4E]/90 px-3.5 py-1.5 text-[11px] font-bold tracking-wide text-[#F3D78D] uppercase">
          <Landmark class="h-3.5 w-3.5 text-[#C89B3C]" />
          <span>Pemerintah Kota Langsa · PKM FST Universitas Samudra</span>
        </div>

        <div class="max-w-xl space-y-4">
          <h1 class="text-2xl font-extrabold leading-tight tracking-tight text-white sm:text-3xl lg:text-4xl">
            Portal Informasi Geospasial &amp; Infografis 5 Gampong
          </h1>
          <p class="text-sm leading-relaxed text-slate-300">
            Sistem informasi terpadu untuk pemantauan spasial tematik, ekosistem pesisir mangrove,
            kesiapsiagaan evakuasi menuju Gampong Sidodadi, dan capaian SDGs Desa Kota Langsa.
          </p>
        </div>

        <div class="grid max-w-2xl gap-3.5 sm:grid-cols-3">
          <div class="rounded-xl border border-white/12 bg-white/5 p-4 backdrop-blur-xs">
            <Globe class="mb-2.5 h-5 w-5 text-[#C89B3C]" />
            <h2 class="text-xs font-extrabold text-white">Peta Interaktif 2D &amp; 3D</h2>
            <p class="mt-1 text-[11px] leading-relaxed text-slate-300">
              Batas wilayah resmi 2026 dengan 5 citra peta dasar resolusi tinggi.
            </p>
          </div>
          <div class="rounded-xl border border-white/12 bg-white/5 p-4 backdrop-blur-xs">
            <Layers class="mb-2.5 h-5 w-5 text-sky-300" />
            <h2 class="text-xs font-extrabold text-white">Indikator Hierarkis</h2>
            <p class="mt-1 text-[11px] leading-relaxed text-slate-300">
              Digitasi poligon area, pinpoint fasilitas, dan jalur drainase atau jalan.
            </p>
          </div>
          <div class="rounded-xl border border-white/12 bg-white/5 p-4 backdrop-blur-xs">
            <ShieldCheck class="mb-2.5 h-5 w-5 text-emerald-300" />
            <h2 class="text-xs font-extrabold text-white">SDGs &amp; Evakuasi</h2>
            <p class="mt-1 text-[11px] leading-relaxed text-slate-300">
              Rekap bulanan 18 indikator SDGs, snapshot bahaya, dan rencana fisik.
            </p>
          </div>
        </div>
      </div>

      <div class="mt-10 border-t border-white/10 pt-5 text-[11px] text-slate-400">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span>Tata Kelola Data Geospasial · Standar RBI BIG 50K &amp; Pemko Langsa 2026</span>
          <span class="font-mono-tabular text-slate-300">4.47400° LU · 97.96800° BT</span>
        </div>
      </div>
    </section>

    <!-- Kolom Kanan: Form Autentikasi Petugas -->
    <section class="flex items-center justify-center p-6 sm:p-10 lg:col-span-5">
      <div class="gov-card w-full max-w-md overflow-hidden border-[#DCE4EE] shadow-lg shadow-[#0B1F3A]/8">
        <div class="border-b border-[#DCE4EE] bg-white px-7 pt-7 pb-5">
          <div class="flex items-center gap-3">
            <div class="flex h-11 w-11 items-center justify-center rounded-xl bg-[#0B1F3A] text-white ring-2 ring-[#C89B3C]/35">
              <MapPinned class="h-5 w-5 text-[#C89B3C]" />
            </div>
            <div>
              <h2 class="text-base font-extrabold text-[#0B1F3A]">
                Masuk Portal Petugas
              </h2>
              <p class="text-xs text-slate-500">
                Akses Studio Digitasi &amp; Dashboard Operasional
              </p>
            </div>
          </div>
        </div>

        <form class="space-y-4 p-7 text-sm" @submit.prevent="handleSubmit">
          <p class="rounded-lg border border-slate-200 bg-[#F8FAFC] px-3.5 py-2.5 text-xs leading-relaxed text-slate-600">
            Gunakan akun terverifikasi instansi untuk memperbarui peta tematik, profil gampong,
            skor SDGs bulanan, dan rencana infrastruktur.
          </p>

          <div>
            <label class="gov-label">Alamat Email Instansi</label>
            <div class="relative">
              <Mail class="pointer-events-none absolute top-2.5 left-3 h-4 w-4 text-slate-400" />
              <input
                v-model="email"
                type="email"
                required
                autocomplete="email"
                placeholder="nama@unsam.ac.id"
                class="gov-input py-2 pr-3 pl-9 text-sm"
              />
            </div>
          </div>

          <div>
            <label class="gov-label">Kata Sandi</label>
            <div class="relative">
              <Lock class="pointer-events-none absolute top-2.5 left-3 h-4 w-4 text-slate-400" />
              <input
                v-model="password"
                type="password"
                required
                autocomplete="current-password"
                placeholder="Masukkan kata sandi"
                class="gov-input py-2 pr-3 pl-9 text-sm"
              />
            </div>
          </div>

          <div
            v-if="errorMessage"
            class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs font-bold text-red-700"
          >
            {{ errorMessage }}
          </div>

          <button
            type="submit"
            :disabled="auth.loading"
            class="gov-btn-navy w-full py-2.5 text-sm font-extrabold"
          >
            <span>{{ auth.loading ? 'Memverifikasi Akun...' : 'Masuk ke Portal Peta' }}</span>
            <ArrowRight v-if="!auth.loading" class="h-4 w-4" />
          </button>

          <div class="relative py-1">
            <div class="absolute inset-0 flex items-center">
              <div class="w-full border-t border-slate-200" />
            </div>
            <div class="relative flex justify-center text-[11px] font-semibold uppercase">
              <span class="bg-white px-2.5 text-slate-400">atau</span>
            </div>
          </div>

          <router-link
            to="/public"
            class="gov-btn-secondary w-full py-2.5 text-xs font-extrabold text-[#0E5A8A]"
          >
            <Globe class="h-3.5 w-3.5" />
            <span>Buka Portal Publik (Viewer Baca Saja)</span>
          </router-link>
        </form>
      </div>
    </section>
  </div>
</template>
