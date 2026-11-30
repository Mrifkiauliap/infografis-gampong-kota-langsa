import React from 'react';
import { 
  Waves, 
  MapPin, 
  Search, 
  HelpCircle, 
  Bell, 
  ShieldCheck, 
  ChevronDown, 
  SlidersHorizontal,
  Compass
} from 'lucide-react';

export default function Header({ 
  villages, 
  activeVillage, 
  onSelectVillage, 
  onOpenAdmin,
  searchQuery,
  setSearchQuery
}) {
  return (
    <header className="h-16 bg-white border-b border-slate-200 px-4 flex items-center justify-between shadow-sm z-30 select-none relative">
      {/* Sisi Kiri: Logo & Identitas PKM / Universitas Samudra */}
      <div className="flex items-center space-x-3 min-w-[280px]">
        <div className="flex items-center justify-center w-10 h-10 rounded-xl bg-gradient-to-tr from-sky-600 to-cyan-500 text-white shadow-md shadow-sky-500/20">
          <Waves className="w-6 h-6 animate-pulse" />
        </div>
        <div>
          <div className="flex items-center space-x-1.5">
            <h1 className="font-extrabold text-sm text-slate-900 tracking-tight">MUARA SAINTEK</h1>
            <span className="text-[10px] bg-sky-100 text-sky-800 font-bold px-1.5 py-0.5 rounded">PKM 2026</span>
          </div>
          <p className="text-[11px] font-medium text-slate-500">Satu Sehat, Maju untuk Berdampak</p>
        </div>

        <div className="hidden lg:block h-7 w-[1px] bg-slate-200 mx-2"></div>

        <div className="hidden xl:flex items-center space-x-2 text-xs text-slate-600">
          <div className="w-6 h-6 rounded-full bg-slate-100 flex items-center justify-center text-sky-700 font-bold text-[10px]">
            FST
          </div>
          <span className="font-semibold text-slate-700">Universitas Samudra</span>
        </div>
      </div>

      {/* Bagian Tengah: Judul Sistem & Pemilih Gampong (5 Gampong Kota Langsa) */}
      <div className="flex flex-col md:flex-row items-center gap-3">
        <div className="text-center hidden sm:block">
          <div className="flex items-center justify-center space-x-2">
            <span className="font-bold text-slate-900 text-sm md:text-base">
              Peta Infografis Geospasial Interaktif
            </span>
            <span className="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold bg-emerald-100 text-emerald-800">
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 mr-1 animate-ping"></span>
              Live Data
            </span>
          </div>
          <p className="text-[11px] text-slate-500 font-normal">
            Kawasan Pesisir & Muara Kota Langsa, Provinsi Aceh
          </p>
        </div>

        {/* Dropdown Pemilih Gampong */}
        <div className="relative group">
          <div className="flex items-center bg-sky-50 border border-sky-200 rounded-lg px-3 py-1.5 hover:bg-sky-100/80 transition-all cursor-pointer shadow-sm">
            <MapPin className="w-4 h-4 text-sky-600 mr-1.5 shrink-0" />
            <select
              aria-label="Pilih Gampong"
              value={activeVillage.id}
              onChange={(e) => {
                const found = villages.find(v => v.id === e.target.value);
                if (found) onSelectVillage(found);
              }}
              className="bg-transparent text-xs font-bold text-sky-950 focus:outline-none cursor-pointer pr-4 appearance-none"
            >
              {villages.map((v) => (
                <option key={v.id} value={v.id} className="text-slate-800 font-medium py-1">
                  {v.nama} ({v.kecamatan.replace('Kecamatan ', '')})
                </option>
              ))}
            </select>
            <ChevronDown className="w-3.5 h-3.5 text-sky-600 pointer-events-none" />
          </div>
        </div>
      </div>

      {/* Sisi Kanan: Pencarian, Status, dan Tombol Mode Admin */}
      <div className="flex items-center space-x-2.5">
        {/* Input Pencarian Cepat */}
        <div className="hidden md:flex items-center bg-slate-100 hover:bg-slate-200/70 transition-colors rounded-lg px-2.5 py-1.5 text-slate-500 text-xs w-44">
          <Search className="w-3.5 h-3.5 mr-1.5 text-slate-400" />
          <input
            type="text"
            placeholder="Cari indikator / titik..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="bg-transparent border-none outline-none text-xs text-slate-800 placeholder-slate-400 w-full"
          />
        </div>

        <button 
          title="Petunjuk Penggunaan"
          className="p-1.5 text-slate-500 hover:text-slate-800 hover:bg-slate-100 rounded-lg transition-colors hidden sm:block"
        >
          <HelpCircle className="w-4 h-4" />
        </button>

        <button 
          title="Notifikasi Lapangan"
          className="p-1.5 text-slate-500 hover:text-slate-800 hover:bg-slate-100 rounded-lg transition-colors relative hidden sm:block"
        >
          <Bell className="w-4 h-4" />
          <span className="absolute top-1 right-1 w-2 h-2 bg-sky-500 rounded-full"></span>
        </button>

        {/* Tombol Kelola Data / Mode Admin */}
        <button
          onClick={onOpenAdmin}
          className="flex items-center space-x-2 bg-gradient-to-r from-sky-700 to-sky-900 hover:from-sky-800 hover:to-slate-900 text-white px-3 py-1.5 rounded-lg text-xs font-semibold shadow-sm hover:shadow transition-all group"
        >
          <SlidersHorizontal className="w-3.5 h-3.5 text-sky-300 group-hover:rotate-45 transition-transform" />
          <span>Kelola Data (Admin)</span>
        </button>
      </div>
    </header>
  );
}
