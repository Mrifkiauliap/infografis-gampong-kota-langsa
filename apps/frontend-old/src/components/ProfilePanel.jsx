import React from 'react';
import { 
  Building, 
  Users, 
  Home, 
  Waves, 
  TreePine, 
  ExternalLink, 
  Info, 
  ChevronRight,
  TrendingUp,
  MapPin,
  CheckCircle2,
  Image as ImageIcon
} from 'lucide-react';

export default function ProfilePanel({ 
  village, 
  onOpenSdgsDetail,
  onOpenGallery,
  onOpenVillageDetail
}) {
  return (
    <aside className="w-84 lg:w-96 bg-white/95 backdrop-blur border-l border-slate-200 flex flex-col h-full shadow-sm z-20 select-none overflow-y-auto">
      {/* Header Panel Profil Desa */}
      <div className="p-3.5 border-b border-slate-100 flex items-center justify-between bg-slate-50/70">
        <div className="flex items-center space-x-2">
          <MapPin className="w-4 h-4 text-sky-600" />
          <h2 className="text-xs font-extrabold tracking-wider uppercase text-slate-800">
            Profil Desa
          </h2>
        </div>
        <span className="text-[10px] bg-sky-100 text-sky-800 font-bold px-1.5 py-0.5 rounded">
          {village.tipe || 'Gampong Terpadu'}
        </span>
      </div>

      <div className="p-4 space-y-4 text-xs">
        {/* Identitas Gampong */}
        <div>
          <div className="flex items-start justify-between">
            <div>
              <h3 className="text-base font-extrabold text-slate-900 leading-snug">
                {village.nama}
              </h3>
              <p className="text-xs text-slate-500 font-medium">
                {village.kecamatan}, {village.kota}
              </p>
            </div>
          </div>

          <div className="mt-2 flex items-center space-x-1.5">
            <span className="w-2 h-2 rounded-full bg-emerald-500"></span>
            <span className="text-[11px] font-bold text-emerald-800">
              {village.status}
            </span>
          </div>

          <p className="mt-2 text-[11px] leading-relaxed text-slate-600 text-justify">
            {village.deskripsi}
          </p>
        </div>

        {/* Galeri Foto Lapangan */}
        {village.galeri && village.galeri.length > 0 && (
          <div className="space-y-1.5">
            <div className="grid grid-cols-3 gap-1.5">
              {village.galeri.map((foto, idx) => (
                <div 
                  key={idx} 
                  onClick={() => onOpenGallery && onOpenGallery(foto)}
                  className="relative group rounded-lg overflow-hidden h-16 bg-slate-100 cursor-pointer border border-slate-200"
                >
                  <img
                    src={foto.url}
                    alt={foto.caption}
                    className="w-full h-full object-cover group-hover:scale-110 transition-transform duration-300"
                  />
                  <div className="absolute inset-0 bg-black/20 group-hover:bg-black/40 transition-colors flex items-center justify-center opacity-0 group-hover:opacity-100">
                    <ImageIcon className="w-4 h-4 text-white" />
                  </div>
                </div>
              ))}
            </div>

            <button
              onClick={() => onOpenGallery && onOpenGallery(village.galeri[0])}
              className="text-[11px] font-bold text-sky-600 hover:text-sky-800 flex items-center space-x-1 transition-colors pt-0.5"
            >
              <span>Lihat Galeri Lapangan</span>
              <ChevronRight className="w-3.5 h-3.5" />
            </button>
          </div>
        )}

        {/* SKOR SDG DESA (Target SDGs Desa Kemendes Berbahasa Indonesia) */}
        <div className="pt-2 border-t border-slate-200/80">
          <div className="flex items-center justify-between mb-1">
            <h4 className="text-xs font-black uppercase text-slate-900 tracking-wide">
              Skor SDG Desa
            </h4>
            <span className="text-[10px] text-slate-500 font-medium">Berdasarkan Survei Lapangan</span>
          </div>

          {/* Grid SDGs Cards */}
          <div className="grid grid-cols-3 gap-2 mt-2">
            {village.sdgs && village.sdgs.map((sdg) => (
              <div
                key={sdg.id}
                title={`${sdg.judul}: ${sdg.deskripsi}`}
                className="bg-slate-50 hover:bg-sky-50/70 border border-slate-200 hover:border-sky-300 rounded-xl p-2 flex flex-col items-center text-center transition-all cursor-pointer group shadow-2xl shadow-slate-100"
                onClick={onOpenSdgsDetail}
              >
                <div 
                  className="w-7 h-7 rounded-full flex items-center justify-center text-white font-extrabold text-[11px] mb-1 shadow-sm"
                  style={{ backgroundColor: sdg.warna || '#0284c7' }}
                >
                  {sdg.nilai}
                </div>
                <div className="text-[9.5px] font-bold text-slate-700 line-clamp-2 leading-tight group-hover:text-sky-900">
                  {sdg.judul}
                </div>
              </div>
            ))}
          </div>

          <button
            onClick={onOpenSdgsDetail}
            className="w-full mt-2.5 py-1.5 text-center text-xs font-bold text-sky-700 hover:text-sky-900 hover:bg-sky-50 rounded-lg border border-sky-200/60 transition-all flex items-center justify-center space-x-1"
          >
            <span>Lihat Detail SDGs Gampong</span>
            <ChevronRight className="w-3.5 h-3.5" />
          </button>
        </div>

        {/* STATISTIK UTAMA (Grid Indikator Angka) */}
        <div className="pt-2 border-t border-slate-200/80">
          <div className="flex items-center justify-between mb-2">
            <h4 className="text-xs font-black uppercase text-slate-900 tracking-wide">
              Statistik Utama
            </h4>
            <span className="text-[10px] text-sky-700 font-bold bg-sky-50 px-1.5 py-0.5 rounded">
              Profil BPS & Lapangan
            </span>
          </div>

          <div className="grid grid-cols-3 gap-2">
            <div className="bg-slate-50 border border-slate-200 rounded-lg p-2 text-center">
              <Building className="w-3.5 h-3.5 text-slate-500 mx-auto mb-0.5" />
              <div className="text-[10px] text-slate-500">Luas Wilayah</div>
              <div className="text-xs font-extrabold text-slate-800">
                {village.statistik?.luasWilayah || '-'} km²
              </div>
            </div>

            <div className="bg-slate-50 border border-slate-200 rounded-lg p-2 text-center">
              <Users className="w-3.5 h-3.5 text-slate-500 mx-auto mb-0.5" />
              <div className="text-[10px] text-slate-500">Penduduk</div>
              <div className="text-xs font-extrabold text-slate-800">
                {village.statistik?.jumlahPenduduk ? village.statistik.jumlahPenduduk.toLocaleString('id-ID') : '-'} jiwa
              </div>
            </div>

            <div className="bg-slate-50 border border-slate-200 rounded-lg p-2 text-center">
              <Home className="w-3.5 h-3.5 text-slate-500 mx-auto mb-0.5" />
              <div className="text-[10px] text-slate-500">Kepala Keluarga</div>
              <div className="text-xs font-extrabold text-slate-800">
                {village.statistik?.kepalaKeluarga || '-'} KK
              </div>
            </div>

            <div className="bg-slate-50 border border-slate-200 rounded-lg p-2 text-center col-span-1.5">
              <Waves className="w-3.5 h-3.5 text-sky-500 mx-auto mb-0.5" />
              <div className="text-[10px] text-slate-500">Garis Pantai</div>
              <div className="text-xs font-extrabold text-sky-700">
                {village.statistik?.garisPantai || '0'} km
              </div>
            </div>

            <div className="bg-slate-50 border border-slate-200 rounded-lg p-2 text-center col-span-2">
              <TreePine className="w-3.5 h-3.5 text-emerald-500 mx-auto mb-0.5" />
              <div className="text-[10px] text-slate-500">Ekosistem Mangrove</div>
              <div className="text-xs font-extrabold text-emerald-700">
                {village.statistik?.ekosistemMangrove || '0'} ha
              </div>
            </div>
          </div>
        </div>

        {/* INDIKATOR KUNCI (Progress Bars) */}
        <div className="pt-2 border-t border-slate-200/80">
          <div className="flex items-center justify-between mb-2">
            <h4 className="text-xs font-black uppercase text-slate-900 tracking-wide">
              Indikator Kunci
            </h4>
            <TrendingUp className="w-3.5 h-3.5 text-slate-400" />
          </div>

          <div className="space-y-2">
            {village.indikatorKunci && village.indikatorKunci.map((ik) => (
              <div key={ik.id} className="space-y-1">
                <div className="flex justify-between text-[11px] font-semibold">
                  <span className="text-slate-700">{ik.nama}</span>
                  <span className="font-extrabold text-slate-900">{ik.nilai}%</span>
                </div>
                <div className="w-full bg-slate-100 rounded-full h-2 overflow-hidden border border-slate-200/60">
                  <div
                    className="h-full rounded-full transition-all duration-700"
                    style={{
                      width: `${ik.nilai}%`,
                      backgroundColor: ik.warna || '#0284c7'
                    }}
                  ></div>
                </div>
              </div>
            ))}
          </div>

          <button
            onClick={onOpenVillageDetail}
            className="w-full mt-3 py-1.5 text-center text-xs font-bold text-slate-700 hover:text-slate-900 hover:bg-slate-100 rounded-lg border border-slate-200 transition-all flex items-center justify-center space-x-1"
          >
            <span>Lihat Detail Selengkapnya</span>
            <ChevronRight className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </aside>
  );
}
