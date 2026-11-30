import React, { useEffect, useRef, useState } from 'react';
import L from 'leaflet';
import { 
  Compass, 
  Plus, 
  Minus, 
  Layers, 
  Globe, 
  Maximize2, 
  RotateCcw,
  Navigation
} from 'lucide-react';

export default function MapContainer({
  activeVillage,
  layerSettings,
  opacity,
  basemap,
  onSelectMarker,
  onUpdateCoords
}) {
  const mapRef = useRef(null);
  const mapInstanceRef = useRef(null);
  const tileLayerGroupRef = useRef(null);
  const markersLayerRef = useRef(null);
  const polygonsLayerRef = useRef(null);
  const [is3dMode, setIs3dMode] = useState(false);

  // Helper membuat Tile Layer sesuai basemap pilihan
  const buildBasemapLayerGroup = (type) => {
    const group = L.layerGroup();

    if (type === 'google_hybrid') {
      // 1. Google Maps Satelit Hybrid (Citra Satelit + Nama Jalan + Nama Tempat Resmi Google)
      L.tileLayer('https://mt{s}.google.com/vt/lyrs=y&x={x}&y={y}&z={z}', {
        subdomains: ['0', '1', '2', '3'],
        maxZoom: 20,
        attribution: '&copy; Google Maps'
      }).addTo(group);
    } else if (type === 'google_roads') {
      // 2. Google Maps Peta Jalan Standar
      L.tileLayer('https://mt{s}.google.com/vt/lyrs=m&x={x}&y={y}&z={z}', {
        subdomains: ['0', '1', '2', '3'],
        maxZoom: 20,
        attribution: '&copy; Google Maps'
      }).addTo(group);
    } else if (type === 'esri_hybrid') {
      // 3. Esri Satelit + Label Batas/Kota + Label Jalan
      L.tileLayer('https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}', {
        maxZoom: 19,
        attribution: '&copy; Esri World Imagery'
      }).addTo(group);
      L.tileLayer('https://server.arcgisonline.com/ArcGIS/rest/services/Reference/World_Boundaries_and_Places/MapServer/tile/{z}/{y}/{x}', {
        maxZoom: 19
      }).addTo(group);
      L.tileLayer('https://server.arcgisonline.com/ArcGIS/rest/services/Reference/World_Transportation/MapServer/tile/{z}/{y}/{x}', {
        maxZoom: 19
      }).addTo(group);
    } else if (type === 'osm') {
      // 4. OpenStreetMap Vektor
      L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
        maxZoom: 19,
        attribution: '&copy; OpenStreetMap'
      }).addTo(group);
    } else if (type === 'topo') {
      // 5. Peta Topografi & Kontur
      L.tileLayer('https://{s}.tile.opentopomap.org/{z}/{x}/{y}.png', {
        maxZoom: 17,
        attribution: '&copy; OpenTopoMap'
      }).addTo(group);
    } else {
      // Fallback ke Google Hybrid
      L.tileLayer('https://mt{s}.google.com/vt/lyrs=y&x={x}&y={y}&z={z}', {
        subdomains: ['0', '1', '2', '3'],
        maxZoom: 20
      }).addTo(group);
    }

    return group;
  };

  // Inisialisasi Peta
  useEffect(() => {
    if (!mapRef.current) return;

    if (!mapInstanceRef.current) {
      const map = L.map(mapRef.current, {
        center: activeVillage.koordinat,
        zoom: activeVillage.zoom || 16,
        zoomControl: false,
        attributionControl: false
      });

      // Tambah Basemap Awal (Default: Google Hybrid dengan nama jalan dan tempat)
      const baseGroup = buildBasemapLayerGroup(basemap || 'google_hybrid').addTo(map);
      tileLayerGroupRef.current = baseGroup;

      // Group untuk Poligon & Marker
      polygonsLayerRef.current = L.layerGroup().addTo(map);
      markersLayerRef.current = L.layerGroup().addTo(map);

      // Event Mouse Move untuk kirim koordinat kursor ke footer
      map.on('mousemove', (e) => {
        if (onUpdateCoords) {
          onUpdateCoords([e.latlng.lat, e.latlng.lng]);
        }
      });

      mapInstanceRef.current = map;
    }
  }, []);

  // Update Basemap jika pilihan berubah
  useEffect(() => {
    if (!mapInstanceRef.current) return;
    if (tileLayerGroupRef.current) {
      mapInstanceRef.current.removeLayer(tileLayerGroupRef.current);
    }

    const newGroup = buildBasemapLayerGroup(basemap).addTo(mapInstanceRef.current);
    tileLayerGroupRef.current = newGroup;
    newGroup.eachLayer(l => l.bringToBack());
  }, [basemap]);

  // Update Posisi Peta saat Gampong Berubah
  useEffect(() => {
    if (!mapInstanceRef.current || !activeVillage) return;
    mapInstanceRef.current.flyTo(activeVillage.koordinat, activeVillage.zoom || 16, {
      duration: 1.2
    });
  }, [activeVillage.id]);

  // Render Poligon Wilayah & Zona Risiko
  useEffect(() => {
    if (!mapInstanceRef.current || !polygonsLayerRef.current) return;
    polygonsLayerRef.current.clearLayers();

    // 1. Render Batas Administrasi Resmi Gampong (BIG)
    if (layerSettings.batasAdministrasi && activeVillage.batasWilayah) {
      const batasPolygon = L.polygon(activeVillage.batasWilayah, {
        color: '#38bdf8',
        dashArray: '6, 6',
        weight: 2.5,
        opacity: 0.9,
        fillColor: '#0284c7',
        fillOpacity: opacity * 0.12,
        interactive: false // Tidak menghalangi klik pada ikon di dalam polygon
      });

      polygonsLayerRef.current.addLayer(batasPolygon);
    }

    // 2. Render Zona Ancaman Bencana / Konservasi
    if (activeVillage.zonaRisiko && activeVillage.zonaRisiko.length > 0) {
      activeVillage.zonaRisiko.forEach((zona) => {
        let visible = true;
        if (zona.kategori === 'abrasi' && !layerSettings.ancamanBencana.abrasi) visible = false;
        if (zona.kategori === 'banjir' && !layerSettings.ancamanBencana.banjir) visible = false;
        if (zona.kategori === 'mangrove' && !layerSettings.ekosistem.mangrove) visible = false;
        if (zona.kategori === 'keanekaragaman' && !layerSettings.ekosistem.biodiversitas) visible = false;

        if (visible && zona.kategori !== 'batas-desa') {
          const polygon = L.polygon(zona.koordinat, {
            color: zona.warna,
            weight: 2,
            opacity: 0.85,
            fillColor: zona.warna,
            fillOpacity: opacity * 0.45
          });

          polygon.bindTooltip(`<strong>${zona.nama}</strong><br/>${zona.deskripsi}`, {
            sticky: true,
            className: 'bg-slate-900 text-white text-xs p-1.5 rounded shadow-lg border border-slate-700'
          });

          polygonsLayerRef.current.addLayer(polygon);
        }
      });
    }
  }, [activeVillage, layerSettings, opacity]);

  // Render Marker Ikon Interaktif
  useEffect(() => {
    if (!mapInstanceRef.current || !markersLayerRef.current) return;
    markersLayerRef.current.clearLayers();

    if (activeVillage.titikPeta && activeVillage.titikPeta.length > 0) {
      activeVillage.titikPeta.forEach((titik) => {
        let visible = true;
        if (titik.kategori === 'kualitas-air' && !layerSettings.kualitasAir.titikPantau) visible = false;
        if (titik.kategori === 'risiko-abrasi' && !layerSettings.ancamanBencana.abrasi) visible = false;
        if (titik.kategori === 'risiko-banjir' && !layerSettings.ancamanBencana.banjir) visible = false;
        if (titik.kategori === 'risiko-rob' && !layerSettings.ancamanBencana.rob) visible = false;
        if (titik.kategori === 'infrastruktur' && !layerSettings.infrastruktur.infrastrukturUtama) visible = false;
        if (titik.kategori === 'teknologi-inovasi' && !layerSettings.teknologi.biomassa) visible = false;

        if (visible) {
          const isGov = titik.id && titik.id.includes('gov');

          const getIconBadge = () => {
            if (isGov) {
              return {
                bg: 'bg-emerald-600',
                ring: 'border-emerald-300 ring-emerald-500/60',
                svg: `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"/></svg>`
              };
            }

            switch (titik.iconType) {
              case 'air':
                return {
                  bg: 'bg-sky-500',
                  ring: 'border-sky-300 ring-sky-400/50',
                  svg: `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22a7 7 0 0 0 7-7c0-2-1-3.9-3-5.5s-3.5-4-4-6.5c-.5 2.5-2 4.9-4 6.5C6 11.1 5 13 5 15a7 7 0 0 0 7 7z"/></svg>`
                };
              case 'abrasi':
                return {
                  bg: 'bg-red-600',
                  ring: 'border-red-300 ring-red-500/50',
                  svg: `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>`
                };
              case 'banjir':
                return {
                  bg: 'bg-blue-600',
                  ring: 'border-blue-300 ring-blue-500/50',
                  svg: `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M2 6c.6.5 1.2 1 2.5 1C7 7 7 5 9.5 5c2.6 0 2.4 2 5 2 2.5 0 2.5-2 5-2 1.3 0 1.9.5 2.5 1"/><path d="M2 12c.6.5 1.2 1 2.5 1 2.5 0 2.5-2 5-2 2.6 0 2.4 2 5 2 2.5 0 2.5-2 5-2 1.3 0 1.9.5 2.5 1"/><path d="M2 18c.6.5 1.2 1 2.5 1 2.5 0 2.5-2 5-2 2.6 0 2.4 2 5 2 2.5 0 2.5-2 5-2 1.3 0 1.9.5 2.5 1"/></svg>`
                };
              case 'biomassa':
                return {
                  bg: 'bg-amber-500',
                  ring: 'border-amber-300 ring-amber-400/50',
                  svg: `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>`
                };
              case 'rumah':
              default:
                return {
                  bg: 'bg-orange-500',
                  ring: 'border-orange-300 ring-orange-400/50',
                  svg: `<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/></svg>`
                };
            }
          };

          const style = getIconBadge();

          const customDivIcon = L.divIcon({
            className: 'custom-interactive-marker',
            html: `
              <div class="relative group cursor-pointer -translate-x-1/2 -translate-y-1/2 flex items-center justify-center">
                <div class="marker-pulse ${style.bg}"></div>
                <div class="relative z-10 w-10 h-10 rounded-full ${style.bg} text-white flex items-center justify-center shadow-xl border-2 border-white ring-2 ${style.ring} transform hover:scale-125 transition-transform duration-200">
                  ${style.svg}
                </div>
                <div class="absolute bottom-11 bg-slate-900/95 backdrop-blur text-white font-extrabold text-[11px] px-2.5 py-1 rounded-lg shadow-xl whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-30 border border-slate-700">
                  ${titik.judul}
                </div>
              </div>
            `,
            iconSize: [40, 40],
            iconAnchor: [20, 20]
          });

          const marker = L.marker(titik.koordinat, { icon: customDivIcon });

          marker.on('click', () => {
            onSelectMarker(titik);
          });

          markersLayerRef.current.addLayer(marker);
        }
      });
    }
  }, [activeVillage, layerSettings]);

  // Kontrol Navigasi
  const handleZoomIn = () => mapInstanceRef.current?.zoomIn();
  const handleZoomOut = () => mapInstanceRef.current?.zoomOut();
  const handleResetCenter = () => {
    if (mapInstanceRef.current && activeVillage) {
      mapInstanceRef.current.flyTo(activeVillage.koordinat, activeVillage.zoom || 16);
    }
  };

  return (
    <div className="relative z-0 flex-1 h-full w-full bg-slate-900 overflow-hidden">
      {/* 3D Perspective Viewport */}
      <div className="map-3d-viewport">
        <div 
          ref={mapRef} 
          className={`map-3d-canvas ${is3dMode ? 'is-3d' : ''}`}
        />
      </div>

      {/* Label Lokasi Pesisir / Selat Malaka Watermark Mirip Contoh */}
      <div className="absolute top-4 left-6 pointer-events-none z-10 select-none hidden md:block">
        <span className="text-white/70 tracking-widest text-lg font-black uppercase drop-shadow-md">
          KOTA LANGSA, ACEH
        </span>
      </div>

      <div className="absolute bottom-16 left-6 pointer-events-none z-10 select-none hidden md:block">
        <span className="text-white/50 tracking-wider text-xs font-semibold italic drop-shadow-md">
          Pesisir Selat Malaka &middot; Data Geospasial Terverifikasi BIG
        </span>
      </div>

      {/* Floating Badge Gampong Terpilih di Bagian Bawah Peta */}
      <div className="absolute bottom-6 left-1/2 -translate-x-1/2 z-20 pointer-events-auto">
        <div className="bg-slate-900/90 backdrop-blur-md border border-slate-700/80 text-white px-4 py-2 rounded-xl shadow-2xl flex items-center space-x-3 transition-all hover:bg-slate-900">
          <div className="w-2.5 h-2.5 rounded-full bg-sky-400 animate-ping"></div>
          <div>
            <div className="text-xs font-extrabold tracking-wide text-sky-200">
              {activeVillage.nama}
            </div>
            <div className="text-[10px] text-slate-300">
              {activeVillage.kecamatan}, Kota Langsa &middot; Posisi Terverifikasi BIG
            </div>
          </div>
        </div>
      </div>

      {/* Kontrol Navigasi Floating di Sisi Kiri Peta */}
      <div className="absolute bottom-8 left-5 z-20 flex flex-col items-center space-y-2 bg-slate-900/80 backdrop-blur-md p-1.5 rounded-xl border border-slate-700/60 shadow-xl">
        <button
          onClick={handleResetCenter}
          title="Pusatkan ke Gampong"
          className="w-8 h-8 rounded-lg bg-slate-800 hover:bg-sky-600 text-slate-200 hover:text-white flex items-center justify-center transition-colors"
        >
          <Globe className="w-4 h-4" />
        </button>

        <button
          onClick={() => {
            if (mapInstanceRef.current) {
              mapInstanceRef.current.setZoom(16);
            }
          }}
          title="Arah Utara / Orientasi"
          className="w-8 h-8 rounded-lg bg-slate-800 hover:bg-sky-600 text-slate-200 hover:text-white flex items-center justify-center transition-colors"
        >
          <Compass className="w-4 h-4" />
        </button>

        <div className="w-6 h-[1px] bg-slate-700"></div>

        <button
          onClick={handleZoomIn}
          title="Perbesar (Zoom In)"
          className="w-8 h-8 rounded-lg bg-slate-800 hover:bg-sky-600 text-slate-200 hover:text-white flex items-center justify-center transition-colors font-bold text-base"
        >
          <Plus className="w-4 h-4" />
        </button>

        <button
          onClick={handleZoomOut}
          title="Perkecil (Zoom Out)"
          className="w-8 h-8 rounded-lg bg-slate-800 hover:bg-sky-600 text-slate-200 hover:text-white flex items-center justify-center transition-colors font-bold text-base"
        >
          <Minus className="w-4 h-4" />
        </button>

        <div className="w-6 h-[1px] bg-slate-700"></div>

        <button
          onClick={() => setIs3dMode(!is3dMode)}
          title="Mode Tampilan 3D / Perspektif"
          className={`w-8 h-8 rounded-lg flex items-center justify-center text-[10px] font-black transition-colors ${
            is3dMode ? 'bg-sky-500 text-white' : 'bg-slate-800 text-slate-200 hover:bg-sky-600 hover:text-white'
          }`}
        >
          3D
        </button>
      </div>
    </div>
  );
}
