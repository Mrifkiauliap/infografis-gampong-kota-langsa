import React, { useState, useEffect } from 'react';
import Header from './components/Header';
import LayerPanel from './components/LayerPanel';
import MapContainer from './components/MapContainer';
import ProfilePanel from './components/ProfilePanel';
import Footer from './components/Footer';
import InfographicModal from './components/InfographicModal';
import AdminModal from './components/AdminModal';
import SdgsDetailModal from './components/SdgsDetailModal';
import { INITIAL_GAMPONG_DATA, INITIAL_LAYERS } from './data/initialData';

const STORAGE_KEY = 'langsa_pkm_villages_v2';

export default function App() {
  // Data 5 Gampong dengan persistensi LocalStorage
  const [villages, setVillages] = useState(() => {
    try {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved) return JSON.parse(saved);
    } catch (e) {
      console.error('Error loading from storage:', e);
    }
    return INITIAL_GAMPONG_DATA;
  });

  // Gampong aktif
  const [activeVillageId, setActiveVillageId] = useState(villages[0]?.id || 'sidodadi');
  const activeVillage = villages.find(v => v.id === activeVillageId) || villages[0];

  // Lapisan Peta
  const [layerSettings, setLayerSettings] = useState(INITIAL_LAYERS);
  const [opacity, setOpacity] = useState(0.6); // 60%
  const [basemap, setBasemap] = useState('google_hybrid'); // Default: Google Maps Satelit Hybrid

  // Modal & Interaksi
  const [selectedMarker, setSelectedMarker] = useState(null);
  const [isAdminOpen, setIsAdminOpen] = useState(false);
  const [isSdgsOpen, setIsSdgsOpen] = useState(false);
  const [cursorCoords, setCursorCoords] = useState(activeVillage?.koordinat || [4.4632, 97.9675]);
  const [searchQuery, setSearchQuery] = useState('');

  // Sinkronisasi ke LocalStorage saat data berubah
  useEffect(() => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(villages));
    } catch (e) {
      console.error('Error saving to storage:', e);
    }
  }, [villages]);

  // Handler Ganti Lapisan Peta
  const handleToggleLayer = (category, sub) => {
    if (sub) {
      setLayerSettings(prev => ({
        ...prev,
        [category]: {
          ...prev[category],
          [sub]: !prev[category][sub]
        }
      }));
    } else {
      setLayerSettings(prev => ({
        ...prev,
        [category]: !prev[category]
      }));
    }
  };

  // Handler Pilih Gampong
  const handleSelectVillage = (village) => {
    setActiveVillageId(village.id);
  };

  // Handler Simpan Data dari Admin
  const handleSaveVillages = (newVillages) => {
    setVillages(newVillages);
  };

  // Handler Reset ke Data Standar
  const handleResetToDefault = () => {
    setVillages(INITIAL_GAMPONG_DATA);
    localStorage.removeItem(STORAGE_KEY);
  };

  return (
    <div className="flex flex-col h-screen w-screen overflow-hidden bg-slate-900 font-sans">
      {/* 1. Header Atas */}
      <Header
        villages={villages}
        activeVillage={activeVillage}
        onSelectVillage={handleSelectVillage}
        onOpenAdmin={() => setIsAdminOpen(true)}
        searchQuery={searchQuery}
        setSearchQuery={setSearchQuery}
      />

      {/* 2. Konten Utama: 3 Kolom Sesuai Desain Referensi */}
      <main className="flex-1 flex overflow-hidden relative">
        {/* Kolom Kiri: Lapisan Peta (Layer GIS, Opacity, Basemap) */}
        <LayerPanel
          layerSettings={layerSettings}
          onToggleLayer={handleToggleLayer}
          opacity={opacity}
          onChangeOpacity={setOpacity}
          basemap={basemap}
          onChangeBasemap={setBasemap}
        />

        {/* Kolom Tengah: Peta Infografis Interaktif */}
        <MapContainer
          activeVillage={activeVillage}
          layerSettings={layerSettings}
          opacity={opacity}
          basemap={basemap}
          onSelectMarker={(marker) => setSelectedMarker(marker)}
          onUpdateCoords={(coords) => setCursorCoords(coords)}
        />

        {/* Kolom Kanan: Profil Desa, Skor SDGs, Statistik & Indikator Kunci */}
        <ProfilePanel
          village={activeVillage}
          onOpenSdgsDetail={() => setIsSdgsOpen(true)}
          onOpenGallery={(foto) => {
            // Bisa buka modal atau gambar
          }}
          onOpenVillageDetail={() => setIsSdgsOpen(true)}
        />
      </main>

      {/* 3. Footer Bawah */}
      <Footer
        activeVillage={activeVillage}
        coordinates={cursorCoords}
        zoomLevel={activeVillage?.zoom || 15}
      />

      {/* 4. Modal Infografis (Saat Marker / Ikon di Peta Diklik) */}
      {selectedMarker && (
        <InfographicModal
          marker={selectedMarker}
          onClose={() => setSelectedMarker(null)}
        />
      )}

      {/* 5. Modal Detail Skor SDGs Desa */}
      {isSdgsOpen && (
        <SdgsDetailModal
          village={activeVillage}
          onClose={() => setIsSdgsOpen(false)}
        />
      )}

      {/* 6. Modal Panel Pengelola Data Lapangan (Admin PKM) */}
      {isAdminOpen && (
        <AdminModal
          villages={villages}
          activeVillageId={activeVillageId}
          onSaveVillages={handleSaveVillages}
          onResetToDefault={handleResetToDefault}
          onClose={() => setIsAdminOpen(false)}
        />
      )}
    </div>
  );
}
