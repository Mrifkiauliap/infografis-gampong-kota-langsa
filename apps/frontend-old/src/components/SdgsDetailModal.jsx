import React from 'react';
import { X, Award, CheckCircle, BarChart3, Info } from 'lucide-react';

export default function SdgsDetailModal({ village, onClose }) {
  if (!village) return null;

  return (
    <div 
      className="fixed inset-0 flex items-center justify-center p-4 bg-slate-950/75 backdrop-blur-sm animate-fadeIn"
      style={{ zIndex: 99999 }}
      onClick={onClose}
    >
      <div 
        className="bg-white rounded-2xl shadow-2xl max-w-2xl w-full max-h-[90vh] overflow-hidden flex flex-col border border-slate-200"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="bg-gradient-to-r from-sky-800 to-indigo-900 p-4 text-white flex items-center justify-between shadow">
          <div className="flex items-center space-x-3">
            <div className="p-2 rounded-xl bg-white/10">
              <Award className="w-5 h-5 text-amber-300" />
            </div>
            <div>
              <span className="text-[10px] font-black uppercase tracking-wider px-2 py-0.5 rounded bg-white/20">
                Nomenklatur Resmi Kemendes PDTT
              </span>
              <h3 className="text-base font-extrabold leading-snug">
                Capaian Skor SDGs {village.nama}
              </h3>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-1.5 rounded-full hover:bg-white/20 text-white transition-colors"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Content */}
        <div className="p-5 overflow-y-auto space-y-4 text-xs text-slate-700">
          <div className="bg-sky-50 border border-sky-100 rounded-xl p-3 flex items-start space-x-2">
            <Info className="w-4 h-4 text-sky-600 shrink-0 mt-0.5" />
            <p className="text-[11px] text-sky-900 leading-relaxed">
              Tolak ukur SDGs Desa disusun berdasarkan 18 Tujuan Pembangunan Berkelanjutan yang disesuaikan dengan kearifan lokal gampong di Aceh. Nilai skor berkisar antara 0 - 100 berdasarkan indikator lapangan.
            </p>
          </div>

          <div className="space-y-3">
            {village.sdgs && village.sdgs.map((sdg) => (
              <div 
                key={sdg.id}
                className="p-3 bg-slate-50 border border-slate-200 rounded-xl hover:border-sky-300 transition-colors"
              >
                <div className="flex items-center justify-between mb-1.5">
                  <div className="flex items-center space-x-2">
                    <span 
                      className="w-6 h-6 rounded-full flex items-center justify-center text-white font-extrabold text-[10px]"
                      style={{ backgroundColor: sdg.warna || '#0284c7' }}
                    >
                      {sdg.nilai}
                    </span>
                    <span className="font-extrabold text-slate-900 text-xs">
                      {sdg.kode}: {sdg.judul}
                    </span>
                  </div>
                  <span className="font-mono font-black text-xs text-sky-700">
                    {sdg.nilai} / 100
                  </span>
                </div>

                <div className="w-full bg-slate-200 rounded-full h-2 mb-2 overflow-hidden">
                  <div 
                    className="h-full rounded-full transition-all duration-700"
                    style={{
                      width: `${sdg.nilai}%`,
                      backgroundColor: sdg.warna || '#0284c7'
                    }}
                  ></div>
                </div>

                <p className="text-[11px] text-slate-600 leading-relaxed pl-8">
                  {sdg.deskripsi}
                </p>
              </div>
            ))}
          </div>
        </div>

        {/* Footer */}
        <div className="p-3.5 bg-slate-50 border-t border-slate-100 flex items-center justify-between">
          <span className="text-[10px] text-slate-500">
            Sumber: Pengolahan Mandiri Tim PKM & Basis Data SDGs Kemendes
          </span>
          <button
            onClick={onClose}
            className="px-4 py-1.5 bg-slate-900 hover:bg-slate-800 text-white rounded-lg text-xs font-bold transition-all shadow-sm"
          >
            Tutup
          </button>
        </div>
      </div>
    </div>
  );
}
