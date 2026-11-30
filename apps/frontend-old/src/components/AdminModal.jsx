import React, { useState } from 'react';
import { 
  X, 
  SlidersHorizontal, 
  Save, 
  Plus, 
  Trash2, 
  Edit3, 
  Download, 
  Upload, 
  RotateCcw, 
  MapPin, 
  FileText, 
  Layers, 
  CheckCircle,
  AlertCircle
} from 'lucide-react';

export default function AdminModal({ 
  villages, 
  onSaveVillages, 
  onResetToDefault,
  onClose,
  activeVillageId
}) {
  const [selectedVillageId, setSelectedVillageId] = useState(activeVillageId || villages[0]?.id || 'sidodadi');
  const [activeTab, setActiveTab] = useState('profil'); // 'profil' | 'titik' | 'backup'
  const [localVillages, setLocalVillages] = useState(JSON.parse(JSON.stringify(villages)));
  const [saveSuccessMsg, setSaveSuccessMsg] = useState('');

  // Gampong yang sedang diedit
  const currentVillageIndex = localVillages.findIndex(v => v.id === selectedVillageId);
  const currentVillage = localVillages[currentVillageIndex] || localVillages[0];

  // State untuk form tambah/edit titik peta
  const [editingPoint, setEditingPoint] = useState(null);
  const [newPoint, setNewPoint] = useState({
    id: '',
    judul: '',
    kategori: 'kualitas-air',
    iconType: 'air',
    koordinat: [4.4632, 97.9675],
    status: 'Normal Terpantau',
    level: 'normal',
    foto: 'https://images.unsplash.com/photo-1544551763-46a013bb70d5?auto=format&fit=crop&w=700&q=80',
    tanggalPantau: 'Mei 2026',
    parameter: [
      { label: 'Parameter 1', nilai: 'Normal' },
      { label: 'Parameter 2', nilai: 'Terkendali' }
    ],
    deskripsi: '',
    rekomendasi: ''
  });

  const showNotification = (msg) => {
    setSaveSuccessMsg(msg);
    setTimeout(() => setSaveSuccessMsg(''), 3000);
  };

  // Handler update field Profil & Statistik
  const handleUpdateProfileField = (field, value) => {
    const updated = [...localVillages];
    updated[currentVillageIndex] = {
      ...updated[currentVillageIndex],
      [field]: value
    };
    setLocalVillages(updated);
  };

  const handleUpdateStatistik = (field, value) => {
    const updated = [...localVillages];
    updated[currentVillageIndex].statistik = {
      ...updated[currentVillageIndex].statistik,
      [field]: parseFloat(value) || 0
    };
    setLocalVillages(updated);
  };

  const handleUpdateSdg = (sdgId, value) => {
    const updated = [...localVillages];
    const sdgList = updated[currentVillageIndex].sdgs.map(s => {
      if (s.id === sdgId) {
        return { ...s, nilai: parseInt(value) || 0 };
      }
      return s;
    });
    updated[currentVillageIndex].sdgs = sdgList;
    setLocalVillages(updated);
  };

  const handleUpdateIndikator = (ikId, value) => {
    const updated = [...localVillages];
    const ikList = updated[currentVillageIndex].indikatorKunci.map(ik => {
      if (ik.id === ikId) {
        return { ...ik, nilai: parseInt(value) || 0 };
      }
      return ik;
    });
    updated[currentVillageIndex].indikatorKunci = ikList;
    setLocalVillages(updated);
  };

  // Handler Titik Peta
  const handleSavePoint = (e) => {
    e.preventDefault();
    const updated = [...localVillages];
    const village = updated[currentVillageIndex];

    if (editingPoint) {
      // Update titik yang sudah ada
      village.titikPeta = village.titikPeta.map(p => p.id === editingPoint.id ? { ...newPoint, id: editingPoint.id } : p);
      showNotification('Titik infografis berhasil diperbarui!');
    } else {
      // Tambah titik baru
      const pointId = `p-${Date.now()}`;
      village.titikPeta = [...(village.titikPeta || []), { ...newPoint, id: pointId }];
      showNotification('Titik infografis baru berhasil ditambahkan!');
    }

    setLocalVillages(updated);
    setEditingPoint(null);
    // Reset form
    setNewPoint({
      id: '',
      judul: '',
      kategori: 'kualitas-air',
      iconType: 'air',
      koordinat: [currentVillage.koordinat[0] + 0.001, currentVillage.koordinat[1] + 0.001],
      status: 'Normal Terpantau',
      level: 'normal',
      foto: 'https://images.unsplash.com/photo-1544551763-46a013bb70d5?auto=format&fit=crop&w=700&q=80',
      tanggalPantau: 'Mei 2026',
      parameter: [
        { label: 'Parameter 1', nilai: 'Normal' },
        { label: 'Parameter 2', nilai: 'Terkendali' }
      ],
      deskripsi: '',
      rekomendasi: ''
    });
  };

  const handleDeletePoint = (pointId) => {
    if (window.confirm('Yakin ingin menghapus titik infografis ini?')) {
      const updated = [...localVillages];
      updated[currentVillageIndex].titikPeta = updated[currentVillageIndex].titikPeta.filter(p => p.id !== pointId);
      setLocalVillages(updated);
      showNotification('Titik berhasil dihapus.');
    }
  };

  const handleEditPointClick = (p) => {
    setEditingPoint(p);
    setNewPoint(JSON.parse(JSON.stringify(p)));
  };

  // Simpan Semua Perubahan ke Aplikasi Utama
  const handleSaveAll = () => {
    onSaveVillages(localVillages);
    showNotification('Seluruh data berhasil disimpan ke sistem!');
  };

  // Ekspor Data JSON
  const handleExportJSON = () => {
    const dataStr = "data:text/json;charset=utf-8," + encodeURIComponent(JSON.stringify(localVillages, null, 2));
    const downloadAnchor = document.createElement('a');
    downloadAnchor.setAttribute("href", dataStr);
    downloadAnchor.setAttribute("download", `data_infografis_gampong_langsa_${new Date().toISOString().slice(0,10)}.json`);
    document.body.appendChild(downloadAnchor);
    downloadAnchor.click();
    downloadAnchor.remove();
    showNotification('File JSON berhasil diunduh!');
  };

  // Impor Data JSON
  const handleImportJSON = (e) => {
    const file = e.target.files[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (event) => {
      try {
        const parsed = JSON.parse(event.target.result);
        if (Array.isArray(parsed) && parsed.length > 0) {
          setLocalVillages(parsed);
          onSaveVillages(parsed);
          showNotification('Data survei lapangan dari file JSON berhasil dimuat!');
        } else {
          alert('Format file JSON tidak sesuai.');
        }
      } catch (err) {
        alert('Gagal membaca file JSON: ' + err.message);
      }
    };
    reader.readAsText(file);
  };

  return (
    <div 
      className="fixed inset-0 flex items-center justify-center p-3 sm:p-6 bg-slate-950/80 backdrop-blur-md animate-fadeIn"
      style={{ zIndex: 99999 }}
      onClick={onClose}
    >
      <div 
        className="bg-white rounded-2xl shadow-2xl max-w-4xl w-full h-[90vh] flex flex-col border border-slate-200 overflow-hidden"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header Modal Admin */}
        <div className="bg-slate-900 text-white p-4 flex items-center justify-between border-b border-slate-800">
          <div className="flex items-center space-x-3">
            <div className="p-2 rounded-xl bg-sky-600/30 text-sky-400 border border-sky-500/40">
              <SlidersHorizontal className="w-5 h-5" />
            </div>
            <div>
              <div className="flex items-center space-x-2">
                <h3 className="text-base font-extrabold tracking-wide">
                  Panel Pengelola Data Lapangan (Admin PKM)
                </h3>
                <span className="text-[10px] bg-sky-500/20 text-sky-300 font-bold px-2 py-0.5 rounded border border-sky-400/30">
                  Wadah Data Dinamis
                </span>
              </div>
              <p className="text-xs text-slate-400">
                Input hasil survei SDGs, statistik gampong, serta titik infografis peta secara mudah
              </p>
            </div>
          </div>

          <button
            onClick={onClose}
            className="p-1.5 rounded-full hover:bg-slate-800 text-slate-400 hover:text-white transition-colors"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Toolbar: Pemilih Gampong & Navigasi Tab */}
        <div className="bg-slate-100/80 px-4 py-2.5 border-b border-slate-200 flex flex-wrap items-center justify-between gap-3 text-xs">
          {/* Pilih Gampong Target */}
          <div className="flex items-center space-x-2">
            <span className="font-bold text-slate-700">Pilih Gampong:</span>
            <select
              aria-label="Pilih Gampong Target untuk diedit"
              value={selectedVillageId}
              onChange={(e) => {
                setSelectedVillageId(e.target.value);
                setEditingPoint(null);
              }}
              className="bg-white border border-slate-300 rounded-lg px-3 py-1.5 font-bold text-slate-900 shadow-sm focus:outline-none focus:ring-2 focus:ring-sky-500"
            >
              {localVillages.map((v) => (
                <option key={v.id} value={v.id}>
                  {v.nama} - {v.kecamatan}
                </option>
              ))}
            </select>
          </div>

          {/* Tab Menu */}
          <div className="flex items-center space-x-1 bg-slate-200 p-1 rounded-xl">
            <button
              onClick={() => setActiveTab('profil')}
              className={`px-3 py-1 rounded-lg font-bold transition-all ${
                activeTab === 'profil' ? 'bg-white text-sky-800 shadow-sm' : 'text-slate-600 hover:text-slate-900'
              }`}
            >
              Profil & SDGs
            </button>
            <button
              onClick={() => setActiveTab('titik')}
              className={`px-3 py-1 rounded-lg font-bold transition-all ${
                activeTab === 'titik' ? 'bg-white text-sky-800 shadow-sm' : 'text-slate-600 hover:text-slate-900'
              }`}
            >
              Titik Peta ({currentVillage.titikPeta?.length || 0})
            </button>
            <button
              onClick={() => setActiveTab('backup')}
              className={`px-3 py-1 rounded-lg font-bold transition-all ${
                activeTab === 'backup' ? 'bg-white text-sky-800 shadow-sm' : 'text-slate-600 hover:text-slate-900'
              }`}
            >
              Ekspor / Impor JSON
            </button>
          </div>
        </div>

        {/* Notifikasi Berhasil */}
        {saveSuccessMsg && (
          <div className="bg-emerald-600 text-white px-4 py-2 text-xs font-bold flex items-center space-x-2 animate-fadeIn">
            <CheckCircle className="w-4 h-4" />
            <span>{saveSuccessMsg}</span>
          </div>
        )}

        {/* Isi Tab */}
        <div className="flex-1 overflow-y-auto p-5 text-xs text-slate-800 space-y-5">
          {/* TAB 1: PROFIL, STATISTIK & SDGS */}
          {activeTab === 'profil' && (
            <div className="space-y-6">
              {/* Seksi Profil Wilayah */}
              <div className="bg-slate-50 border border-slate-200 rounded-xl p-4 space-y-3">
                <h4 className="font-extrabold text-sm text-slate-900 border-b border-slate-200 pb-2">
                  1. Informasi Wilayah Gampong
                </h4>
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                  <div>
                    <label className="block text-[11px] font-bold text-slate-600 mb-1">Nama Gampong</label>
                    <input
                      type="text"
                      value={currentVillage.nama}
                      onChange={(e) => handleUpdateProfileField('nama', e.target.value)}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2.5 py-1.5 focus:outline-none focus:ring-1 focus:ring-sky-500 font-semibold"
                    />
                  </div>
                  <div>
                    <label className="block text-[11px] font-bold text-slate-600 mb-1">Kecamatan</label>
                    <input
                      type="text"
                      value={currentVillage.kecamatan}
                      onChange={(e) => handleUpdateProfileField('kecamatan', e.target.value)}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2.5 py-1.5 focus:outline-none focus:ring-1 focus:ring-sky-500 font-semibold"
                    />
                  </div>
                  <div>
                    <label className="block text-[11px] font-bold text-slate-600 mb-1">Status / Tipe Desa</label>
                    <input
                      type="text"
                      value={currentVillage.status}
                      onChange={(e) => handleUpdateProfileField('status', e.target.value)}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2.5 py-1.5 focus:outline-none focus:ring-1 focus:ring-sky-500 font-semibold"
                    />
                  </div>
                </div>

                <div>
                  <label className="block text-[11px] font-bold text-slate-600 mb-1">Deskripsi & Potensi Gampong</label>
                  <textarea
                    rows={3}
                    value={currentVillage.deskripsi}
                    onChange={(e) => handleUpdateProfileField('deskripsi', e.target.value)}
                    className="w-full bg-white border border-slate-300 rounded-lg p-2.5 focus:outline-none focus:ring-1 focus:ring-sky-500 leading-relaxed font-normal"
                  />
                </div>
              </div>

              {/* Seksi Statistik Utama */}
              <div className="bg-slate-50 border border-slate-200 rounded-xl p-4 space-y-3">
                <h4 className="font-extrabold text-sm text-slate-900 border-b border-slate-200 pb-2">
                  2. Statistik Utama (Data BPS / Survei Lapangan)
                </h4>
                <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
                  <div>
                    <label className="block text-[10px] font-bold text-slate-600 mb-1">Luas Wilayah (km²)</label>
                    <input
                      type="number"
                      step="0.01"
                      value={currentVillage.statistik?.luasWilayah || 0}
                      onChange={(e) => handleUpdateStatistik('luasWilayah', e.target.value)}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2 py-1.5 font-bold"
                    />
                  </div>
                  <div>
                    <label className="block text-[10px] font-bold text-slate-600 mb-1">Penduduk (Jiwa)</label>
                    <input
                      type="number"
                      value={currentVillage.statistik?.jumlahPenduduk || 0}
                      onChange={(e) => handleUpdateStatistik('jumlahPenduduk', e.target.value)}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2 py-1.5 font-bold"
                    />
                  </div>
                  <div>
                    <label className="block text-[10px] font-bold text-slate-600 mb-1">Kepala Keluarga (KK)</label>
                    <input
                      type="number"
                      value={currentVillage.statistik?.kepalaKeluarga || 0}
                      onChange={(e) => handleUpdateStatistik('kepalaKeluarga', e.target.value)}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2 py-1.5 font-bold"
                    />
                  </div>
                  <div>
                    <label className="block text-[10px] font-bold text-slate-600 mb-1">Garis Pantai (km)</label>
                    <input
                      type="number"
                      step="0.1"
                      value={currentVillage.statistik?.garisPantai || 0}
                      onChange={(e) => handleUpdateStatistik('garisPantai', e.target.value)}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2 py-1.5 font-bold text-sky-700"
                    />
                  </div>
                  <div>
                    <label className="block text-[10px] font-bold text-slate-600 mb-1">Mangrove (ha)</label>
                    <input
                      type="number"
                      value={currentVillage.statistik?.ekosistemMangrove || 0}
                      onChange={(e) => handleUpdateStatistik('ekosistemMangrove', e.target.value)}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2 py-1.5 font-bold text-emerald-700"
                    />
                  </div>
                </div>
              </div>

              {/* Seksi Skor SDGs Desa */}
              <div className="bg-slate-50 border border-slate-200 rounded-xl p-4 space-y-3">
                <div className="flex items-center justify-between border-b border-slate-200 pb-2">
                  <h4 className="font-extrabold text-sm text-slate-900">
                    3. Skor Indikator SDGs Desa (Skala 0 - 100)
                  </h4>
                  <span className="text-[10px] text-slate-500 font-semibold">
                    Bahasa Indonesia Sesuai Kemendes
                  </span>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                  {currentVillage.sdgs && currentVillage.sdgs.map((sdg) => (
                    <div key={sdg.id} className="p-2.5 bg-white border border-slate-200 rounded-xl space-y-1">
                      <div className="flex justify-between items-center text-xs font-bold">
                        <span className="text-slate-800">{sdg.judul}</span>
                        <span className="font-mono text-sky-800 font-black">{sdg.nilai} / 100</span>
                      </div>
                      <input
                        type="range"
                        min="0"
                        max="100"
                        value={sdg.nilai}
                        onChange={(e) => handleUpdateSdg(sdg.id, e.target.value)}
                        className="w-full h-1.5 bg-slate-200 rounded-lg appearance-none cursor-pointer accent-sky-600"
                      />
                    </div>
                  ))}
                </div>
              </div>

              {/* Seksi Indikator Kunci */}
              <div className="bg-slate-50 border border-slate-200 rounded-xl p-4 space-y-3">
                <h4 className="font-extrabold text-sm text-slate-900 border-b border-slate-200 pb-2">
                  4. Indikator Kunci Lapangan (%)
                </h4>

                <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                  {currentVillage.indikatorKunci && currentVillage.indikatorKunci.map((ik) => (
                    <div key={ik.id} className="p-2.5 bg-white border border-slate-200 rounded-xl space-y-1">
                      <div className="flex justify-between items-center text-xs font-bold">
                        <span className="text-slate-800">{ik.nama}</span>
                        <span className="font-mono text-slate-900">{ik.nilai}%</span>
                      </div>
                      <input
                        type="range"
                        min="0"
                        max="100"
                        value={ik.nilai}
                        onChange={(e) => handleUpdateIndikator(ik.id, e.target.value)}
                        className="w-full h-1.5 bg-slate-200 rounded-lg appearance-none cursor-pointer accent-emerald-600"
                      />
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}

          {/* TAB 2: KELOLA TITIK PETA & INFOGRAFIS */}
          {activeTab === 'titik' && (
            <div className="space-y-5">
              {/* Form Tambah / Edit Titik */}
              <form onSubmit={handleSavePoint} className="bg-sky-50/70 border border-sky-200 rounded-2xl p-4 space-y-3">
                <div className="flex items-center justify-between border-b border-sky-200/80 pb-2">
                  <div className="flex items-center space-x-2">
                    <MapPin className="w-4 h-4 text-sky-700" />
                    <h4 className="font-extrabold text-sm text-sky-950">
                      {editingPoint ? 'Edit Titik Infografis Terpilih' : 'Tambah Titik Infografis Baru di Peta'}
                    </h4>
                  </div>
                  {editingPoint && (
                    <button
                      type="button"
                      onClick={() => setEditingPoint(null)}
                      className="text-xs text-sky-800 font-bold hover:underline"
                    >
                      Batal Edit
                    </button>
                  )}
                </div>

                <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                  <div className="md:col-span-2">
                    <label className="block text-[11px] font-bold text-slate-700 mb-1">
                      Nama / Judul Titik Infografis *
                    </label>
                    <input
                      type="text"
                      required
                      placeholder="Contoh: Titik Pantau Kualitas Air Muara Sidodadi"
                      value={newPoint.judul}
                      onChange={(e) => setNewPoint({ ...newPoint, judul: e.target.value })}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2.5 py-1.5 focus:outline-none focus:ring-1 focus:ring-sky-500 font-semibold"
                    />
                  </div>

                  <div>
                    <label className="block text-[11px] font-bold text-slate-700 mb-1">
                      Kategori Peta *
                    </label>
                    <select
                      aria-label="Kategori Peta Titik Infografis"
                      value={newPoint.kategori}
                      onChange={(e) => {
                        const kat = e.target.value;
                        let icon = 'rumah';
                        if (kat === 'kualitas-air') icon = 'air';
                        if (kat === 'risiko-abrasi') icon = 'abrasi';
                        if (kat === 'risiko-banjir' || kat === 'risiko-rob') icon = 'banjir';
                        if (kat === 'teknologi-inovasi') icon = 'biomassa';
                        setNewPoint({ ...newPoint, kategori: kat, iconType: icon });
                      }}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2.5 py-1.5 font-bold focus:outline-none"
                    >
                      <option value="kualitas-air">Kualitas Air (Air Bersih/Muara)</option>
                      <option value="risiko-abrasi">Ancaman Abrasi Pesisir</option>
                      <option value="risiko-banjir">Zona Rawan Banjir</option>
                      <option value="risiko-rob">Genangan Pasang Rob</option>
                      <option value="infrastruktur">Infrastruktur & Pemukiman</option>
                      <option value="teknologi-inovasi">Teknologi & Inovasi Biomassa</option>
                    </select>
                  </div>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
                  <div>
                    <label className="block text-[10px] font-bold text-slate-700 mb-1">Lintang (Latitude)</label>
                    <input
                      type="number"
                      step="0.0001"
                      required
                      value={newPoint.koordinat[0]}
                      onChange={(e) => setNewPoint({ ...newPoint, koordinat: [parseFloat(e.target.value), newPoint.koordinat[1]] })}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2 py-1.5 font-mono font-bold"
                    />
                  </div>

                  <div>
                    <label className="block text-[10px] font-bold text-slate-700 mb-1">Bujur (Longitude)</label>
                    <input
                      type="number"
                      step="0.0001"
                      required
                      value={newPoint.koordinat[1]}
                      onChange={(e) => setNewPoint({ ...newPoint, koordinat: [newPoint.koordinat[0], parseFloat(e.target.value)] })}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2 py-1.5 font-mono font-bold"
                    />
                  </div>

                  <div>
                    <label className="block text-[10px] font-bold text-slate-700 mb-1">Status Lapangan</label>
                    <input
                      type="text"
                      value={newPoint.status}
                      onChange={(e) => setNewPoint({ ...newPoint, status: e.target.value })}
                      placeholder="Contoh: Kualitas Baik / Risiko Tinggi"
                      className="w-full bg-white border border-slate-300 rounded-lg px-2 py-1.5 font-semibold"
                    />
                  </div>

                  <div>
                    <label className="block text-[10px] font-bold text-slate-700 mb-1">Tanggal Pantau</label>
                    <input
                      type="text"
                      value={newPoint.tanggalPantau}
                      onChange={(e) => setNewPoint({ ...newPoint, tanggalPantau: e.target.value })}
                      className="w-full bg-white border border-slate-300 rounded-lg px-2 py-1.5 font-semibold"
                    />
                  </div>
                </div>

                <div>
                  <label className="block text-[11px] font-bold text-slate-700 mb-1">URL Foto Dokumentasi Lapangan</label>
                  <input
                    type="url"
                    value={newPoint.foto}
                    onChange={(e) => setNewPoint({ ...newPoint, foto: e.target.value })}
                    className="w-full bg-white border border-slate-300 rounded-lg px-2.5 py-1.5 text-xs font-mono"
                  />
                </div>

                <div>
                  <label className="block text-[11px] font-bold text-slate-700 mb-1">Deskripsi Hasil Pengamatan Lapangan</label>
                  <textarea
                    rows={2}
                    required
                    value={newPoint.deskripsi}
                    onChange={(e) => setNewPoint({ ...newPoint, deskripsi: e.target.value })}
                    placeholder="Uraian kondisi aktual lapangan, temuan riset, atau keluhan masyarakat..."
                    className="w-full bg-white border border-slate-300 rounded-lg p-2 leading-relaxed"
                  />
                </div>

                <div>
                  <label className="block text-[11px] font-bold text-slate-700 mb-1">Rekomendasi Tindakan / Solusi</label>
                  <textarea
                    rows={2}
                    value={newPoint.rekomendasi}
                    onChange={(e) => setNewPoint({ ...newPoint, rekomendasi: e.target.value })}
                    placeholder="Langkah penanganan atau usulan program..."
                    className="w-full bg-white border border-slate-300 rounded-lg p-2 leading-relaxed"
                  />
                </div>

                <div className="flex justify-end pt-2">
                  <button
                    type="submit"
                    className="px-4 py-2 bg-sky-700 hover:bg-sky-800 text-white rounded-xl font-bold flex items-center space-x-1.5 shadow-sm transition-all"
                  >
                    <Plus className="w-4 h-4" />
                    <span>{editingPoint ? 'Simpan Perubahan Titik' : 'Tambahkan Titik ke Peta'}</span>
                  </button>
                </div>
              </form>

              {/* Daftar Titik yang Tersimpan pada Gampong Ini */}
              <div className="space-y-2">
                <h4 className="font-extrabold text-sm text-slate-900">
                  Daftar Titik Infografis di {currentVillage.nama} ({currentVillage.titikPeta?.length || 0} Titik)
                </h4>

                <div className="divide-y divide-slate-200 border border-slate-200 rounded-xl overflow-hidden bg-white">
                  {currentVillage.titikPeta && currentVillage.titikPeta.map((titik) => (
                    <div key={titik.id} className="p-3 flex items-center justify-between hover:bg-slate-50 transition-colors">
                      <div className="flex items-center space-x-3">
                        <div className="w-8 h-8 rounded-full bg-sky-100 text-sky-700 flex items-center justify-center font-bold shrink-0">
                          <MapPin className="w-4 h-4" />
                        </div>
                        <div>
                          <div className="font-bold text-slate-900">{titik.judul}</div>
                          <div className="text-[11px] text-slate-500 font-mono">
                            {titik.koordinat[0].toFixed(4)}° N, {titik.koordinat[1].toFixed(4)}° E &middot; <span className="capitalize font-sans text-sky-800 font-semibold">{titik.kategori.replace('-', ' ')}</span>
                          </div>
                        </div>
                      </div>

                      <div className="flex items-center space-x-1.5">
                        <button
                          onClick={() => handleEditPointClick(titik)}
                          className="p-1.5 text-slate-500 hover:text-sky-700 hover:bg-sky-50 rounded-lg transition-colors"
                          title="Edit Titik"
                        >
                          <Edit3 className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => handleDeletePoint(titik.id)}
                          className="p-1.5 text-slate-500 hover:text-red-700 hover:bg-red-50 rounded-lg transition-colors"
                          title="Hapus Titik"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </div>
                  ))}

                  {(!currentVillage.titikPeta || currentVillage.titikPeta.length === 0) && (
                    <div className="p-6 text-center text-slate-400">
                      Belum ada titik infografis pada gampong ini. Silakan tambahkan menggunakan form di atas.
                    </div>
                  )}
                </div>
              </div>
            </div>
          )}

          {/* TAB 3: BACKUP / EKSPOR / IMPOR JSON */}
          {activeTab === 'backup' && (
            <div className="space-y-4">
              <div className="bg-slate-50 border border-slate-200 rounded-2xl p-5 space-y-4">
                <h4 className="font-extrabold text-sm text-slate-900 flex items-center space-x-2">
                  <Download className="w-4 h-4 text-sky-600" />
                  <span>Cadangkan / Ekspor Seluruh Data PKM ke File JSON</span>
                </h4>
                <p className="text-slate-600 leading-relaxed text-xs">
                  Seluruh data yang telah diinput di lapangan (5 gampong, statistik, skor SDGs, indikator kunci, dan titik-titik infografis peta) dapat diunduh dalam 1 file JSON. File ini dapat dibuka kembali di laptop lain kapan saja tanpa kehilangan data.
                </p>
                <button
                  onClick={handleExportJSON}
                  className="px-4 py-2 bg-slate-900 hover:bg-slate-800 text-white rounded-xl font-bold flex items-center space-x-2 shadow-sm transition-all text-xs"
                >
                  <Download className="w-4 h-4" />
                  <span>Unduh File JSON Data PKM</span>
                </button>
              </div>

              <div className="bg-slate-50 border border-slate-200 rounded-2xl p-5 space-y-4">
                <h4 className="font-extrabold text-sm text-slate-900 flex items-center space-x-2">
                  <Upload className="w-4 h-4 text-emerald-600" />
                  <span>Muat / Impor Data Hasil Survei dari File JSON</span>
                </h4>
                <p className="text-slate-600 leading-relaxed text-xs">
                  Jika Anda memiliki file data survei terbaru dari anggota tim atau surveyor lain, silakan pilih filenya di bawah ini untuk langsung diterapkan ke peta dashboard.
                </p>
                <input
                  type="file"
                  accept=".json"
                  onChange={handleImportJSON}
                  className="text-xs text-slate-600 file:mr-3 file:py-2 file:px-4 file:rounded-xl file:border-0 file:text-xs file:font-bold file:bg-emerald-600 file:text-white hover:file:bg-emerald-700 cursor-pointer"
                />
              </div>

              <div className="bg-red-50/70 border border-red-200 rounded-2xl p-5 space-y-3">
                <h4 className="font-extrabold text-sm text-red-950 flex items-center space-x-2">
                  <RotateCcw className="w-4 h-4 text-red-600" />
                  <span>Reset ke Data Standar (Seed Data PKM)</span>
                </h4>
                <p className="text-red-800 leading-relaxed text-xs">
                  Kembalikan seluruh data ke kondisi awal bawaan sistem Kota Langsa (menghapus perubahan baru di browser).
                </p>
                <button
                  onClick={() => {
                    if (window.confirm('Apakah Anda yakin ingin mengembalikan seluruh data ke standar awal?')) {
                      onResetToDefault();
                      setLocalVillages(JSON.parse(JSON.stringify(villages)));
                      showNotification('Data telah berhasil di-reset ke standar bawaan!');
                    }
                  }}
                  className="px-4 py-2 bg-red-600 hover:bg-red-700 text-white rounded-xl font-bold flex items-center space-x-2 shadow-sm transition-all text-xs"
                >
                  <RotateCcw className="w-4 h-4" />
                  <span>Reset ke Data Standar</span>
                </button>
              </div>
            </div>
          )}
        </div>

        {/* Modal Footer */}
        <div className="p-3.5 bg-slate-100 border-t border-slate-200 flex items-center justify-between">
          <span className="text-[11px] text-slate-500 font-medium">
            Perubahan disimpan otomatis di browser (Local Storage)
          </span>

          <div className="flex items-center space-x-2">
            <button
              onClick={onClose}
              className="px-4 py-2 bg-slate-200 hover:bg-slate-300 text-slate-800 rounded-xl text-xs font-bold transition-all"
            >
              Tutup
            </button>
            <button
              onClick={handleSaveAll}
              className="px-5 py-2 bg-sky-700 hover:bg-sky-800 text-white rounded-xl text-xs font-bold transition-all shadow-md flex items-center space-x-1.5"
            >
              <Save className="w-4 h-4" />
              <span>Terapkan Perubahan</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
