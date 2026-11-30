import React from 'react';
import { ShieldCheck, HardDriveDownload } from 'lucide-react';

export default function Footer({ activeVillage, coordinates, zoomLevel }) {
  const latStr = coordinates ? coordinates[0].toFixed(4) : '4.4632';
  const lngStr = coordinates ? coordinates[1].toFixed(4) : '97.9675';

  return (
    <footer className="h-7 bg-slate-900 border-t border-slate-800 px-4 flex items-center justify-between text-[11px] text-slate-400 select-none z-30">
      {/* Sisi Kiri: Tim PKM, Mitra & Sumber Data */}
      <div className="flex items-center space-x-2 truncate">
        <span className="text-slate-300 font-medium">
          Desa & Visualisasi: © PKM 2026 - FST Universitas Samudra
        </span>
        <span className="text-slate-600">|</span>
        <span className="truncate">
          Sumber Data: BIG, KLHK, BMKG, Pemko Langsa, Survei Lapangan 2026
        </span>
        <span className="text-slate-600">|</span>
        <span>Waktu Data: Mei 2026</span>
      </div>

      {/* Sisi Kanan: Koordinat Kursor, Zoom, dan Status Koneksi */}
      <div className="flex items-center space-x-3 shrink-0">
        <div className="hidden sm:flex items-center space-x-1 font-mono text-[10px]">
          <span>Koordinat:</span>
          <span className="text-sky-300">{latStr}° N, {lngStr}° E</span>
        </div>

        <span className="text-slate-600 hidden sm:inline">|</span>

        <div className="flex items-center space-x-1 text-[10px]">
          <span>Zoom:</span>
          <span className="text-slate-200 font-semibold">{zoomLevel || 15}</span>
        </div>

        <span className="text-slate-600">|</span>

        <div className="flex items-center space-x-1 text-emerald-400 text-[10px] font-medium">
          <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
          <span>Sistem Aktif</span>
        </div>
      </div>
    </footer>
  );
}
