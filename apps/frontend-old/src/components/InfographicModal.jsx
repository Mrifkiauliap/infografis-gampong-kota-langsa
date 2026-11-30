import React from 'react';
import { 
  X, 
  MapPin, 
  Calendar, 
  CheckCircle2, 
  AlertTriangle, 
  Info, 
  ArrowRight,
  ExternalLink,
  ShieldAlert,
  Droplet,
  Home,
  Zap,
  Activity
} from 'lucide-react';

export default function InfographicModal({ marker, onClose }) {
  if (!marker) return null;

  const getCategoryTheme = () => {
    switch (marker.kategori) {
      case 'kualitas-air':
        return {
          badge: 'bg-sky-100 text-sky-800 border-sky-300',
          titleColor: 'text-sky-950',
          headerBg: 'from-sky-700 to-sky-900',
          icon: <Droplet className="w-5 h-5 text-sky-300" />
        };
      case 'risiko-abrasi':
      case 'risiko-banjir':
      case 'risiko-rob':
        return {
          badge: 'bg-red-100 text-red-800 border-red-300',
          titleColor: 'text-red-950',
          headerBg: 'from-red-700 to-rose-900',
          icon: <AlertTriangle className="w-5 h-5 text-red-300" />
        };
      case 'teknologi-inovasi':
        return {
          badge: 'bg-amber-100 text-amber-800 border-amber-300',
          titleColor: 'text-amber-950',
          headerBg: 'from-amber-600 to-yellow-800',
          icon: <Zap className="w-5 h-5 text-amber-200" />
        };
      case 'infrastruktur':
      default:
        return {
          badge: 'bg-orange-100 text-orange-800 border-orange-300',
          titleColor: 'text-slate-900',
          headerBg: 'from-slate-800 to-slate-950',
          icon: <Home className="w-5 h-5 text-orange-300" />
        };
    }
  };

  const theme = getCategoryTheme();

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
        {/* Modal Header */}
        <div className={`bg-gradient-to-r ${theme.headerBg} p-4 text-white flex items-center justify-between shadow`}>
          <div className="flex items-center space-x-3">
            <div className="p-2 rounded-xl bg-white/10 backdrop-blur-md">
              {theme.icon}
            </div>
            <div>
              <span className="text-[10px] font-black uppercase tracking-wider px-2 py-0.5 rounded bg-white/20">
                Infografis Lapangan
              </span>
              <h3 className="text-base font-extrabold mt-0.5 leading-snug line-clamp-1">
                {marker.judul}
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

        {/* Modal Body */}
        <div className="p-5 overflow-y-auto space-y-4 text-xs text-slate-700">
          {/* Baris Status & Koordinat */}
          <div className="flex flex-wrap items-center justify-between gap-2 p-2.5 bg-slate-50 border border-slate-200 rounded-xl">
            <div className="flex items-center space-x-2">
              <span className={`px-2.5 py-1 rounded-lg text-xs font-bold border ${theme.badge}`}>
                Status: {marker.status || 'Aktif Terpantau'}
              </span>
            </div>

            <div className="flex items-center space-x-4 text-[11px] text-slate-500">
              <div className="flex items-center space-x-1">
                <MapPin className="w-3.5 h-3.5 text-sky-600" />
                <span className="font-mono">{marker.koordinat[0].toFixed(4)}° N, {marker.koordinat[1].toFixed(4)}° E</span>
              </div>
              <div className="flex items-center space-x-1">
                <Calendar className="w-3.5 h-3.5 text-slate-400" />
                <span>{marker.tanggalPantau || 'Survei 2026'}</span>
              </div>
            </div>
          </div>

          {/* Foto Lapangan */}
          {marker.foto && (
            <div className="relative rounded-xl overflow-hidden h-52 bg-slate-900 border border-slate-200 shadow-inner group">
              <img
                src={marker.foto}
                alt={marker.judul}
                className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
              />
              <div className="absolute bottom-0 inset-x-0 bg-gradient-to-t from-black/80 via-black/30 to-transparent p-3 text-white">
                <p className="text-[11px] font-medium text-slate-200">
                  Dokumentasi Pengamatan Lapangan &middot; Tim PKM Universitas Samudra
                </p>
              </div>
            </div>
          )}

          {/* Parameter Uji & Indikator Kunci Lapangan */}
          {marker.parameter && marker.parameter.length > 0 && (
            <div>
              <h4 className="font-extrabold text-xs text-slate-900 uppercase tracking-wide mb-2 flex items-center space-x-1.5">
                <Activity className="w-4 h-4 text-sky-600" />
                <span>Parameter & Data Pengukuran Lapangan</span>
              </h4>

              <div className="grid grid-cols-2 sm:grid-cols-4 gap-2">
                {marker.parameter.map((param, idx) => (
                  <div 
                    key={idx}
                    className="p-2.5 bg-sky-50/60 border border-sky-100 rounded-xl text-center"
                  >
                    <span className="text-[10px] text-slate-500 font-medium block">
                      {param.label}
                    </span>
                    <span className="text-xs font-black text-sky-950 mt-0.5 block">
                      {param.nilai}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Deskripsi Pengamatan */}
          <div>
            <h4 className="font-extrabold text-xs text-slate-900 uppercase tracking-wide mb-1 flex items-center space-x-1.5">
              <Info className="w-4 h-4 text-slate-500" />
              <span>Deskripsi Temuan Lapangan</span>
            </h4>
            <p className="text-slate-600 leading-relaxed text-justify bg-slate-50 p-3 rounded-xl border border-slate-100">
              {marker.deskripsi}
            </p>
          </div>

          {/* Rekomendasi & Rencana Tindak Lanjut */}
          {marker.rekomendasi && (
            <div className="bg-emerald-50/80 border border-emerald-200 rounded-xl p-3">
              <div className="flex items-center space-x-1.5 text-emerald-900 font-extrabold text-xs mb-1">
                <CheckCircle2 className="w-4 h-4 text-emerald-600" />
                <span>Rekomendasi Tindakan & Mitigasi</span>
              </div>
              <p className="text-emerald-800 text-[11px] leading-relaxed">
                {marker.rekomendasi}
              </p>
            </div>
          )}
        </div>

        {/* Modal Footer */}
        <div className="p-3.5 bg-slate-50 border-t border-slate-100 flex items-center justify-between">
          <span className="text-[10px] text-slate-500">
            Data validasi Tim Pengabdian / PKM Kota Langsa
          </span>
          <button
            onClick={onClose}
            className="px-4 py-1.5 bg-slate-900 hover:bg-slate-800 text-white rounded-lg text-xs font-bold transition-all shadow-sm"
          >
            Tutup Tampilan
          </button>
        </div>
      </div>
    </div>
  );
}
