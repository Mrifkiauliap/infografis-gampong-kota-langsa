import React from 'react';
import { 
  Layers, 
  AlertTriangle, 
  TreePine, 
  Droplet, 
  Building2, 
  Zap, 
  Sliders, 
  Map, 
  CheckSquare, 
  Square,
  Sparkles,
  ShieldCheck
} from 'lucide-react';

export default function LayerPanel({
  layerSettings,
  onToggleLayer,
  opacity,
  onChangeOpacity,
  basemap,
  onChangeBasemap
}) {
  return (
    <aside className="w-72 bg-white/95 backdrop-blur border-r border-slate-200 flex flex-col h-full shadow-sm z-20 select-none overflow-y-auto">
      {/* Judul Panel */}
      <div className="p-3.5 border-b border-slate-100 flex items-center justify-between bg-slate-50/70">
        <div className="flex items-center space-x-2">
          <Layers className="w-4 h-4 text-sky-600" />
          <h2 className="text-xs font-extrabold tracking-wider uppercase text-slate-800">
            Lapisan Peta
          </h2>
        </div>
        <span className="text-[10px] bg-slate-200 text-slate-700 font-bold px-1.5 py-0.5 rounded">
          Filter GIS
        </span>
      </div>

      <div className="p-3.5 space-y-4 flex-1 text-xs">
        {/* Batas Administrasi Resmi BIG */}
        <div className="space-y-1.5">
          <div className="flex items-center space-x-1.5 text-slate-800 font-extrabold text-[11px]">
            <span className="text-sky-600 font-black">◆</span>
            <span>Batas Wilayah Gampong (BIG)</span>
          </div>
          <div className="pl-3 space-y-1 text-slate-600">
            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.batasAdministrasi}
                  onChange={() => onToggleLayer('batasAdministrasi')}
                  className="rounded text-sky-600 focus:ring-sky-400 cursor-pointer accent-sky-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-bold text-slate-800">Batas Administrasi Gampong</span>
              </div>
              <span className="w-3.5 h-3.5 rounded border-2 border-dashed border-sky-500 bg-sky-100 shrink-0"></span>
            </label>
          </div>
        </div>

        {/* Kategori 1: Ancaman Bencana (Risiko) */}
        <div className="space-y-1.5 pt-1 border-t border-slate-100">
          <div className="flex items-center space-x-1.5 text-slate-700 font-bold text-[11px]">
            <span className="text-red-500 font-black">◆</span>
            <span>Ancaman Bencana (Risiko)</span>
          </div>

          <div className="pl-3 space-y-1 text-slate-600">
            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.ancamanBencana.abrasi}
                  onChange={() => onToggleLayer('ancamanBencana', 'abrasi')}
                  className="rounded text-red-600 focus:ring-red-400 cursor-pointer accent-red-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-medium">Risiko Abrasi</span>
              </div>
              <span className="w-3.5 h-3.5 rounded bg-red-500/80 shrink-0"></span>
            </label>

            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.ancamanBencana.banjir}
                  onChange={() => onToggleLayer('ancamanBencana', 'banjir')}
                  className="rounded text-red-600 focus:ring-red-400 cursor-pointer accent-red-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-medium">Risiko Banjir</span>
              </div>
              <span className="w-3.5 h-3.5 rounded bg-red-500/80 shrink-0"></span>
            </label>

            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.ancamanBencana.rob}
                  onChange={() => onToggleLayer('ancamanBencana', 'rob')}
                  className="rounded text-red-600 focus:ring-red-400 cursor-pointer accent-red-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-medium">Risiko Rob / Pasang Air Laut</span>
              </div>
              <span className="w-3.5 h-3.5 rounded bg-red-500/80 shrink-0"></span>
            </label>
          </div>
        </div>

        {/* Kategori 2: Keanekaragaman & Ekosistem */}
        <div className="space-y-1.5 pt-1 border-t border-slate-100">
          <div className="flex items-center space-x-1.5 text-slate-700 font-bold text-[11px]">
            <span className="text-emerald-500 font-black">◆</span>
            <span>Keanekaragaman & Ekosistem</span>
          </div>

          <div className="pl-3 space-y-1 text-slate-600">
            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.ekosistem.biodiversitas}
                  onChange={() => onToggleLayer('ekosistem', 'biodiversitas')}
                  className="rounded text-emerald-600 focus:ring-emerald-400 cursor-pointer accent-emerald-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-medium">Biodiversitas Pesisir</span>
              </div>
              <span className="w-3.5 h-3.5 rounded bg-emerald-500/80 shrink-0"></span>
            </label>

            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.ekosistem.mangrove}
                  onChange={() => onToggleLayer('ekosistem', 'mangrove')}
                  className="rounded text-emerald-600 focus:ring-emerald-400 cursor-pointer accent-emerald-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-medium">Hutan Mangrove</span>
              </div>
              <span className="w-3.5 h-3.5 rounded bg-emerald-500/80 shrink-0"></span>
            </label>
          </div>
        </div>

        {/* Kategori 3: Kualitas Air */}
        <div className="space-y-1.5 pt-1 border-t border-slate-100">
          <div className="flex items-center space-x-1.5 text-slate-700 font-bold text-[11px]">
            <span className="text-sky-500 font-black">◆</span>
            <span>Kualitas Air</span>
          </div>

          <div className="pl-3 space-y-1 text-slate-600">
            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.kualitasAir.titikPantau}
                  onChange={() => onToggleLayer('kualitasAir', 'titikPantau')}
                  className="rounded text-sky-600 focus:ring-sky-400 cursor-pointer accent-sky-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-medium">Titik Pantau Kualitas Air</span>
              </div>
              <Droplet className="w-3.5 h-3.5 text-sky-600 fill-sky-500 shrink-0" />
            </label>
          </div>
        </div>

        {/* Kategori 4: Infrastruktur & Perencanaan */}
        <div className="space-y-1.5 pt-1 border-t border-slate-100">
          <div className="flex items-center space-x-1.5 text-slate-700 font-bold text-[11px]">
            <span className="text-amber-500 font-black">◆</span>
            <span>Infrastruktur & Perencanaan</span>
          </div>

          <div className="pl-3 space-y-1 text-slate-600">
            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.infrastruktur.infrastrukturUtama}
                  onChange={() => onToggleLayer('infrastruktur', 'infrastrukturUtama')}
                  className="rounded text-amber-600 focus:ring-amber-400 cursor-pointer accent-amber-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-medium">Infrastruktur & Pemukiman</span>
              </div>
              <span className="w-3.5 h-3.5 rounded bg-amber-500/80 shrink-0"></span>
            </label>

            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.infrastruktur.masterplan}
                  onChange={() => onToggleLayer('infrastruktur', 'masterplan')}
                  className="rounded text-amber-600 focus:ring-amber-400 cursor-pointer accent-amber-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-medium">Rencana Tata Ruang Gampong</span>
              </div>
              <span className="w-3.5 h-3.5 rounded bg-amber-500/80 shrink-0"></span>
            </label>
          </div>
        </div>

        {/* Kategori 5: Teknologi & Inovasi */}
        <div className="space-y-1.5 pt-1 border-t border-slate-100">
          <div className="flex items-center space-x-1.5 text-slate-700 font-bold text-[11px]">
            <span className="text-yellow-500 font-black">◆</span>
            <span>Teknologi & Inovasi</span>
          </div>

          <div className="pl-3 space-y-1 text-slate-600">
            <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={layerSettings.teknologi.biomassa}
                  onChange={() => onToggleLayer('teknologi', 'biomassa')}
                  className="rounded text-yellow-600 focus:ring-yellow-400 cursor-pointer accent-yellow-600 w-3.5 h-3.5"
                />
                <span className="group-hover:text-slate-900 font-medium">Prototype Teknologi Biomassa</span>
              </div>
              <Zap className="w-3.5 h-3.5 text-yellow-600 fill-yellow-500 shrink-0" />
            </label>
          </div>
        </div>

        {/* Kategori 6: Sumberdaya & Satwa */}
        <div className="pt-1 border-t border-slate-100">
          <label className="flex items-center justify-between hover:bg-slate-50 p-1 rounded cursor-pointer group">
            <div className="flex items-center space-x-2">
              <input
                type="checkbox"
                checked={layerSettings.sumberdaya}
                onChange={() => onToggleLayer('sumberdaya')}
                className="rounded text-slate-600 focus:ring-slate-400 cursor-pointer accent-slate-600 w-3.5 h-3.5"
              />
              <span className="group-hover:text-slate-900 font-medium text-slate-700">Sumberdaya Pesisir & Satwa</span>
            </div>
          </label>
        </div>

        {/* Transparansi Slider (0% - 100%) */}
        <div className="pt-3 border-t border-slate-200">
          <div className="flex items-center justify-between mb-1 text-[11px] font-bold text-slate-700">
            <span>Transparansi Layer</span>
            <span className="text-sky-700 font-black">{Math.round(opacity * 100)}%</span>
          </div>
          <input
            type="range"
            min="0.1"
            max="1.0"
            step="0.05"
            value={opacity}
            onChange={(e) => onChangeOpacity(parseFloat(e.target.value))}
            className="w-full h-1.5 bg-slate-200 rounded-lg appearance-none cursor-pointer accent-sky-600"
          />
        </div>

        {/* Pemilihan Basemap Lengkap dengan Nama Jalan & Google Maps */}
        <div className="pt-2">
          <label className="block text-[11px] font-bold text-slate-700 mb-1">
            Basemap (Peta Dasar)
          </label>
          <div className="relative">
            <select
              aria-label="Pilih Basemap"
              value={basemap}
              onChange={(e) => onChangeBasemap(e.target.value)}
              className="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 text-xs font-bold text-slate-800 focus:outline-none focus:ring-2 focus:ring-sky-500 cursor-pointer"
            >
              <option value="google_hybrid">⭐ Google Maps Satelit Hybrid (Nama Jalan & Tempat)</option>
              <option value="esri_hybrid">Esri Satelit Hybrid (+ Label Jalan & Kota)</option>
              <option value="google_roads">Google Maps Peta Jalan Standar</option>
              <option value="osm">Peta Vektor OpenStreetMap</option>
              <option value="topo">Peta Topografi & Kontur</option>
            </select>
          </div>
        </div>
      </div>
    </aside>
  );
}
