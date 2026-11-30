export const NAMA_BULAN = [
  'Rekap Tahunan',
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
] as const

export function formatPeriode(tahun: number, bulan: number): string {
  if (!bulan || bulan < 1 || bulan > 12) {
    return `Tahun ${tahun}`
  }
  return `${NAMA_BULAN[bulan]} ${tahun}`
}

export function formatRupiah(nilai: number | null | undefined): string {
  if (nilai === null || nilai === undefined || Number.isNaN(nilai)) return '—'
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(nilai)
}

export function labelHazardAHC(level: string): string {
  const map: Record<string, string> = {
    belum_diklasifikasi: 'Belum Diklasifikasi (Menunggu Kalibrasi AHC)',
    rendah: 'Bahaya Rendah (AHC Kelas 1)',
    sedang: 'Bahaya Sedang (AHC Kelas 2)',
    tinggi: 'Bahaya Tinggi (AHC Kelas 3)',
    sangat_tinggi: 'Bahaya Sangat Tinggi (AHC Kelas 4)',
  }
  return map[level] || level
}

export function badgeHazardAHC(level: string): string {
  const map: Record<string, string> = {
    belum_diklasifikasi: 'bg-slate-100 text-slate-700 border-slate-300',
    rendah: 'bg-emerald-50 text-emerald-700 border-emerald-200',
    sedang: 'bg-amber-50 text-amber-800 border-amber-200',
    tinggi: 'bg-orange-50 text-orange-800 border-orange-300',
    sangat_tinggi: 'bg-red-50 text-red-700 border-red-300',
  }
  return map[level] || 'bg-slate-100 text-slate-700 border-slate-300'
}

export function badgeStatusRencana(status: string): string {
  const map: Record<string, string> = {
    diusulkan: 'bg-slate-100 text-slate-700 border-slate-300',
    perencanaan: 'bg-sky-50 text-sky-700 border-sky-200',
    prioritas: 'bg-red-50 text-red-700 border-red-200',
    berjalan: 'bg-amber-50 text-amber-800 border-amber-200',
    selesai: 'bg-emerald-50 text-emerald-700 border-emerald-200',
  }
  return map[status] || 'bg-slate-100 text-slate-700 border-slate-300'
}
