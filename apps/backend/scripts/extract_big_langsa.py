"""
Ekstraktor shapefile BIG 1:50.000 (data/maps/KAB_LANGSA) menjadi SQL seed
0005_target_5_gampong_seed.up.sql & .down.sql untuk 5 gampong sasaran PKM Kota Langsa.

Menghasilkan:
- Pembaruan permission RBAC (`evacuation:write`, `infrastructure:write`) & label SDGs Bahasa Indonesia
- Penggantian data sampel lama menjadi tepat 5 gampong sasaran:
  1. Gampong Sidodadi (Langsa Lama, is_evacuation_hub = 1 / Titik Kumpul Evakuasi)
  2. Gampong Sidorejo (Langsa Lama)
  3. Gampong Pondok Pabrik (Langsa Lama)
  4. Gampong Pondok Keumuning (Langsa Lama)
  5. Gampong Sungai Pauh (Langsa Barat - fokus perumahan dekat Kuala Langsa & Matang Seulimeng)
- Poligon wilayah gampong yang diturunkan dari titik Geuchik resmi BIG + kliping batas kecamatan BIG
- Fitur geospasial nyata BIG 50K (`batas-kecamatan-big`, `permukiman-big`, `jaringan-jalan-big`, `sungai-alur-big`, `garis-pantai-big`)
- Contoh rekap bulanan (Mei 2026) + parameter manual SDGs + titik pantau kedalaman + kotak abrasi + snapshot evakuasi + rencana infrastruktur
"""

from __future__ import annotations

import json
import math
import os
import struct
from pathlib import Path


ROOT = Path(__file__).resolve().parents[3]
SHP_DIR = ROOT / "data" / "maps" / "KAB_LANGSA"
MIG_DIR = Path(__file__).resolve().parents[1] / "migrations"

# Koridor studi 5 gampong + jalur ke Matang Seulimeng & Kuala Langsa
STUDY_BBOX = (97.9260, 4.4420, 98.0220, 4.5280)


def read_dbf(path: Path) -> list[dict[str, str]]:
    with path.open("rb") as f:
        hdr = f.read(32)
        num_rec, hdr_len, rec_len = struct.unpack("<IHH", hdr[4:12])
        fields: list[tuple[str, int]] = []
        while f.tell() < hdr_len - 1:
            fld = f.read(32)
            if not fld or fld[0] == 0x0D:
                break
            name = fld[:11].split(b"\x00")[0].decode("latin1")
            fields.append((name, fld[16]))
        f.seek(hdr_len)
        rows: list[dict[str, str]] = []
        for idx in range(num_rec):
            rec = f.read(rec_len)
            if not rec or len(rec) < rec_len:
                break
            if rec[0] == 0x2A:
                rows.append({"_deleted": "1"})
                continue
            pos = 1
            row: dict[str, str] = {"_idx": str(idx)}
            for name, flen in fields:
                row[name] = rec[pos : pos + flen].decode("latin1", "ignore").strip()
                pos += flen
            rows.append(row)
        return rows


def read_shp(path: Path) -> list[dict]:
    records: list[dict] = []
    with path.open("rb") as f:
        f.seek(100)
        while True:
            rh = f.read(8)
            if len(rh) < 8:
                break
            _rec_num, clen = struct.unpack(">II", rh)
            data = f.read(clen * 2)
            if len(data) < 4:
                break
            stype = struct.unpack("<I", data[:4])[0]
            if stype == 0:
                records.append({"type": "Null"})
            elif stype in (1, 11, 21):
                x, y = struct.unpack("<dd", data[4:20])
                records.append({"type": "Point", "coords": (x, y)})
            elif stype in (3, 5, 13, 15, 23, 25):
                bbox = struct.unpack("<4d", data[4:36])
                nparts, npts = struct.unpack("<2I", data[36:44])
                parts = list(struct.unpack(f"<{nparts}I", data[44 : 44 + 4 * nparts]))
                off = 44 + 4 * nparts
                pts = [struct.unpack("<2d", data[off + 16 * i : off + 16 * (i + 1)]) for i in range(npts)]
                rings: list[list[tuple[float, float]]] = []
                for p_i, start in enumerate(parts):
                    end = parts[p_i + 1] if p_i + 1 < nparts else npts
                    rings.append(pts[start:end])
                gtype = "Polygon" if stype in (5, 15, 25) else "LineString"
                records.append({"type": gtype, "bbox": bbox, "rings": rings})
            else:
                records.append({"type": "Unsupported"})
    return records


def point_line_dist(pt: tuple[float, float], a: tuple[float, float], b: tuple[float, float]) -> float:
    dx, dy = b[0] - a[0], b[1] - a[1]
    if dx == 0 and dy == 0:
        return math.hypot(pt[0] - a[0], pt[1] - a[1])
    t = max(0.0, min(1.0, ((pt[0] - a[0]) * dx + (pt[1] - a[1]) * dy) / (dx * dx + dy * dy)))
    return math.hypot(pt[0] - (a[0] + t * dx), pt[1] - (a[1] + t * dy))


def rdp(pts: list[tuple[float, float]], eps: float) -> list[tuple[float, float]]:
    if len(pts) < 3:
        return pts
    dmax = 0.0
    idx = 0
    for i in range(1, len(pts) - 1):
        d = point_line_dist(pts[i], pts[0], pts[-1])
        if d > dmax:
            idx = i
            dmax = d
    if dmax > eps:
        left = rdp(pts[: idx + 1], eps)
        right = rdp(pts[idx:], eps)
        return left[:-1] + right
    return [pts[0], pts[-1]]


def simplify_ring(ring: list[tuple[float, float]], eps: float = 0.00018, precision: int = 5) -> list[list[float]]:
    if len(ring) < 4:
        return [[round(x, precision), round(y, precision)] for x, y in ring]
    closed = ring[0] == ring[-1]
    base = ring[:-1] if closed else ring
    simp = rdp(base, eps)
    if len(simp) < 3:
        simp = base[:3]
    out = [[round(x, precision), round(y, precision)] for x, y in simp]
    if out[0] != out[-1]:
        out.append(out[0])
    return out


def simplify_line(pts: list[tuple[float, float]], eps: float = 0.00018, precision: int = 5) -> list[list[float]]:
    simp = rdp(pts, eps)
    return [[round(x, precision), round(y, precision)] for x, y in simp]


def clip_poly_halfplane(poly: list[tuple[float, float]], ax: float, ay: float, bx: float, by: float) -> list[tuple[float, float]]:
    """Sutherland-Hodgman half-plane clip: keep points closer to A(ax,ay) than B(bx,by)."""
    if not poly:
        return []
    mx, my = (ax + bx) / 2.0, (ay + by) / 2.0
    nx, ny = ax - bx, ay - by

    def inside(p: tuple[float, float]) -> bool:
        return (p[0] - mx) * nx + (p[1] - my) * ny >= -1e-12

    def intersect(p1: tuple[float, float], p2: tuple[float, float]) -> tuple[float, float]:
        d1 = (p1[0] - mx) * nx + (p1[1] - my) * ny
        d2 = (p2[0] - mx) * nx + (p2[1] - my) * ny
        denom = d1 - d2
        if abs(denom) < 1e-15:
            return p1
        t = d1 / denom
        return (p1[0] + t * (p2[0] - p1[0]), p1[1] + t * (p2[1] - p1[1]))

    out: list[tuple[float, float]] = []
    prev = poly[-1]
    for cur in poly:
        c_in = inside(cur)
        p_in = inside(prev)
        if c_in:
            if not p_in:
                out.append(intersect(prev, cur))
            out.append(cur)
        elif p_in:
            out.append(intersect(prev, cur))
        prev = cur
    return out


def bbox_intersects(bb: tuple[float, float, float, float], ref: tuple[float, float, float, float]) -> bool:
    return not (bb[2] < ref[0] or bb[0] > ref[2] or bb[3] < ref[1] or bb[1] > ref[3])


def sql_str(s: str) -> str:
    return "'" + s.replace("\\", "\\\\").replace("'", "''") + "'"


def main() -> None:
    pem_rows = read_dbf(SHP_DIR / "PEMERINTAHAN_PT_50K.dbf")
    pem_shp = read_shp(SHP_DIR / "PEMERINTAHAN_PT_50K.shp")
    kec_rows = read_dbf(SHP_DIR / "ADMINISTRASIKECAMATAN_AR_50K.dbf")
    kec_shp = read_shp(SHP_DIR / "ADMINISTRASIKECAMATAN_AR_50K.shp")
    pemuk_shp = read_shp(SHP_DIR / "PEMUKIMAN_AR_50K.shp")
    pemuk_rows = read_dbf(SHP_DIR / "PEMUKIMAN_AR_50K.dbf")
    jalan_shp = read_shp(SHP_DIR / "JALAN_LN_50K.shp")
    jalan_rows = read_dbf(SHP_DIR / "JALAN_LN_50K.dbf")
    sungai_shp = read_shp(SHP_DIR / "SUNGAI_LN_50K.shp")
    sungai_rows = read_dbf(SHP_DIR / "SUNGAI_LN_50K.dbf")
    pantai_shp = read_shp(SHP_DIR / "GARISRPANTAI_LN_50K.shp")

    def find_geuchik(substr: str) -> tuple[float, float]:
        for r, g in zip(pem_rows, pem_shp):
            if substr.lower() in r.get("NAMOBJ", "").lower() and g["type"] == "Point":
                return g["coords"]  # (lng, lat)
        raise RuntimeError(f"Koordinat Geuchik tidak ditemukan: {substr}")

    pts = {
        "pondok-keumuning": find_geuchik("Pondok Kemuning"),
        "pondok-pabrik": find_geuchik("Pondok Pabrik"),
        "sidodadi": find_geuchik("Sidodadi"),
        "sidorejo": find_geuchik("Sidorejo"),
        "sungai-pauh": find_geuchik("Gampong Sungaipauh"),
    }

    # Titik Geuchik sekitar dari PEMERINTAHAN_PT_50K agar batas Voronoi mengikuti tetangga nyata BIG
    neighbor_pts = {
        "baro-langsa-lama": find_geuchik("Baro Langsa Lama"),
        "pondok-kelapa": find_geuchik("Pondok Kelapa"),
        "peukan-langsa": find_geuchik("Peukan Langsa"),
        "matang-seulimeng": find_geuchik("Matangseulimeng"),
        "kuala-langsa": find_geuchik("Kuala Langsa"),
        "timbang-langsa": find_geuchik("Timbang Langsa"),
    }

    # Poligon kecamatan nyata dari ADMINISTRASIKECAMATAN_AR_50K BIG 50K
    kec_langsa_barat_ring = kec_shp[5]["rings"][0][:-1]   # Kec[5] = LANGSA BARAT (area daratan utama)
    kec_langsa_lama_ring = kec_shp[10]["rings"][0][:-1]   # Kec[10] = LANGSALAMA

    lama_voronoi_seeds = {
        "pondok-keumuning": pts["pondok-keumuning"],
        "pondok-pabrik": pts["pondok-pabrik"],
        "sidodadi": pts["sidodadi"],
        "sidorejo": pts["sidorejo"],
        "baro-langsa-lama": neighbor_pts["baro-langsa-lama"],
        "pondok-kelapa": neighbor_pts["pondok-kelapa"],
        "peukan-langsa": neighbor_pts["peukan-langsa"],
    }

    barat_voronoi_seeds = {
        "sungai-pauh": pts["sungai-pauh"],
        "matang-seulimeng": neighbor_pts["matang-seulimeng"],
        "kuala-langsa": neighbor_pts["kuala-langsa"],
        "timbang-langsa": neighbor_pts["timbang-langsa"],
        "peukan-langsa": neighbor_pts["peukan-langsa"],
    }

    def voronoi_cell(slug: str, seeds: dict[str, tuple[float, float]], base_poly: list[tuple[float, float]]) -> list[list[float]]:
        ax, ay = seeds[slug]
        poly = list(base_poly)
        for other_slug, (bx, by) in seeds.items():
            if other_slug == slug:
                continue
            poly = clip_poly_halfplane(poly, ax, ay, bx, by)
        return simplify_ring(poly, eps=0.00012, precision=6)

    gampong_polygons = {}
    for slug in ("pondok-keumuning", "pondok-pabrik", "sidodadi", "sidorejo"):
        cell = voronoi_cell(slug, lama_voronoi_seeds, kec_langsa_lama_ring)
        gampong_polygons[slug] = json.dumps({"type": "Polygon", "coordinates": [cell]}, separators=(",", ":"))

    # Sungai Pauh diklip terhadap poligon Kecamatan Langsa Barat BIG + tetangga (Matang Seulimeng, Kuala Langsa, Peukan Langsa)
    sp_ring = voronoi_cell("sungai-pauh", barat_voronoi_seeds, kec_langsa_barat_ring)
    gampong_polygons["sungai-pauh"] = json.dumps({"type": "Polygon", "coordinates": [sp_ring]}, separators=(",", ":"))

    # Simpan juga GeoJSON 5 gampong sasaran ke data/maps/gampong_5_sasaran.geojson
    geojson_out = {
        "type": "FeatureCollection",
        "features": [
            {
                "type": "Feature",
                "properties": {"slug": f"gampong-{slug}", "center_lng": pts[slug][0], "center_lat": pts[slug][1]},
                "geometry": json.loads(gampong_polygons[slug]),
            }
            for slug in ("sidodadi", "sidorejo", "pondok-pabrik", "pondok-keumuning", "sungai-pauh")
        ],
    }
    (ROOT / "data" / "maps" / "gampong_5_sasaran.geojson").write_text(
        json.dumps(geojson_out, indent=2), encoding="utf-8"
    )

    # Ekstrak Fitur Referensi BIG 50K di dalam STUDY_BBOX
    kec_features = []
    for r, g in zip(kec_rows, kec_shp):
        if g["type"] == "Polygon" and bbox_intersects(g["bbox"], STUDY_BBOX):
            name = r.get("NAMOBJ", "Kecamatan")
            ring = simplify_ring(g["rings"][0], eps=0.00025, precision=5)
            kec_features.append((f"Batas Kecamatan {name.title()}", "Polygon", None, None, json.dumps({"type": "Polygon", "coordinates": [ring]}, separators=(",", ":")), {"sumber": "BIG RBI 50K", "kecamatan": name.title()}))

    pemuk_features = []
    for i, (r, g) in enumerate(zip(pemuk_rows, pemuk_shp)):
        if g["type"] == "Polygon" and bbox_intersects(g["bbox"], STUDY_BBOX):
            ring = simplify_ring(g["rings"][0], eps=0.00015, precision=5)
            if len(ring) >= 4:
                pemuk_features.append((f"Kawasan Permukiman BIG #{i+1}", "Polygon", None, None, json.dumps({"type": "Polygon", "coordinates": [ring]}, separators=(",", ":")), {"sumber": "BIG RBI 50K", "jenis": r.get("REMARK", "Permukiman")}))
        if len(pemuk_features) >= 45:
            break

    jalan_features = []
    for i, (r, g) in enumerate(zip(jalan_rows, jalan_shp)):
        remark = r.get("REMARK", "")
        if g["type"] == "LineString" and bbox_intersects(g["bbox"], STUDY_BBOX) and remark in ("Jalan Arteri", "Jalan Kolektor", "Jalan Lokal"):
            line = simplify_line(g["rings"][0], eps=0.0002, precision=5)
            if len(line) >= 2:
                jalan_features.append((f"{remark} BIG #{i+1}", "LineString", None, None, json.dumps({"type": "LineString", "coordinates": line}, separators=(",", ":")), {"sumber": "BIG RBI 50K", "kelas_jalan": remark}))
        if len(jalan_features) >= 120:
            break

    sungai_features = []
    for i, (r, g) in enumerate(zip(sungai_rows, sungai_shp)):
        if g["type"] == "LineString" and bbox_intersects(g["bbox"], STUDY_BBOX):
            line = simplify_line(g["rings"][0], eps=0.0002, precision=5)
            if len(line) >= 2:
                nm = r.get("NAMOBJ") or r.get("REMARK") or "Alur Sungai"
                sungai_features.append((f"{nm} #{i+1}", "LineString", None, None, json.dumps({"type": "LineString", "coordinates": line}, separators=(",", ":")), {"sumber": "BIG RBI 50K", "keterangan": r.get("REMARK", "Sungai")}))
        if len(sungai_features) >= 70:
            break

    pantai_features = []
    for i, g in enumerate(pantai_shp):
        if g["type"] == "LineString" and bbox_intersects(g["bbox"], STUDY_BBOX):
            line = simplify_line(g["rings"][0], eps=0.00022, precision=5)
            if len(line) >= 2:
                pantai_features.append((f"Garis Pantai BIG #{i+1}", "LineString", None, None, json.dumps({"type": "LineString", "coordinates": line}, separators=(",", ":")), {"sumber": "BIG RBI 50K"}))

    up_sql: list[str] = [
        "-- 0005_target_5_gampong_seed.up.sql",
        "-- Dihasilkan oleh apps/backend/scripts/extract_big_langsa.py dari shapefile BIG 1:50.000 (data/maps/KAB_LANGSA).",
        "-- Menyelaraskan RBAC, SDGs Bahasa Indonesia, 5 gampong sasaran, rekap bulanan Mei 2026,",
        "-- lapisan peta tematik + vektor BIG, snapshot lokasi evakuasi, dan rencana infrastruktur.",
        "",
        "INSERT IGNORE INTO permissions (code, name, group_name, description) VALUES",
        "('evacuation:write', 'Kelola Snapshot Evakuasi', 'Evakuasi & Snapshot', 'Membuat, mengubah, dan menghapus snapshot lokasi evakuasi dan kelas bahaya AHC'),",
        "('infrastructure:write', 'Kelola Rencana Infrastruktur', 'Infrastruktur', 'Menambah, mengubah, dan menghapus database rencana infrastruktur dan tata ruang ke depan');",
        "",
        "INSERT IGNORE INTO role_permissions (role_id, permission_id)",
        "SELECT r.id, p.id FROM roles r CROSS JOIN permissions p",
        "WHERE r.slug = 'admin' AND p.code IN ('evacuation:write', 'infrastructure:write');",
        "",
        "INSERT IGNORE INTO role_permissions (role_id, permission_id)",
        "SELECT r.id, p.id FROM roles r CROSS JOIN permissions p",
        "WHERE r.slug = 'operator' AND p.code IN ('evacuation:write', 'infrastructure:write');",
        "",
        "-- Perbarui judul master SDGs Desa ke Bahasa Indonesia",
        "UPDATE sdg_goals SET title = 'Desa Tanpa Kemiskinan' WHERE code = 'SDG-01';",
        "UPDATE sdg_goals SET title = 'Desa Tanpa Kelaparan' WHERE code = 'SDG-02';",
        "UPDATE sdg_goals SET title = 'Desa Sehat dan Sejahtera' WHERE code = 'SDG-03';",
        "UPDATE sdg_goals SET title = 'Desa Layak Air Bersih & Sanitasi' WHERE code = 'SDG-06';",
        "UPDATE sdg_goals SET title = 'Pertumbuhan Ekonomi Desa Merata' WHERE code = 'SDG-08';",
        "UPDATE sdg_goals SET title = 'Desa Peduli Lingkungan Laut & Pesisir' WHERE code = 'SDG-14';",
        "",
        "-- Kategori & Lapisan Peta Tambahan (Referensi BIG & Evakuasi)",
        "INSERT IGNORE INTO map_layer_categories (slug, nama, sort_order) VALUES",
        "('evakuasi-titik-kumpul', 'Evakuasi & Titik Kumpul', 6),",
        "('referensi-big', 'Referensi Geospasial BIG 50K', 7);",
        "",
        "INSERT IGNORE INTO map_layers (category_id, slug, nama, geometry_type, color_hex, icon_key, default_visible, sort_order, is_active)",
        "SELECT c.id, v.slug, v.nama, v.geometry_type, v.color_hex, v.icon_key, v.default_visible, v.sort_order, 1 FROM (",
        "    SELECT 'evakuasi-titik-kumpul' AS cat, 'titik-kumpul-evakuasi' AS slug, 'Titik Kumpul & Jalur Evakuasi' AS nama, 'point' AS geometry_type, '#0D9488' AS color_hex, 'shield-check' AS icon_key, 1 AS default_visible, 1 AS sort_order",
        "    UNION ALL SELECT 'referensi-big', 'batas-kecamatan-big', 'Batas Kecamatan BIG 50K', 'polygon', '#64748B', 'map', 0, 1",
        "    UNION ALL SELECT 'referensi-big', 'permukiman-big', 'Zona Permukiman BIG 50K', 'polygon', '#F59E0B', 'home', 1, 2",
        "    UNION ALL SELECT 'referensi-big', 'jaringan-jalan-big', 'Jaringan Jalan BIG 50K', 'line', '#475569', 'route', 0, 3",
        "    UNION ALL SELECT 'referensi-big', 'sungai-alur-big', 'Sungai & Alur BIG 50K', 'line', '#0284C7', 'waves', 1, 4",
        "    UNION ALL SELECT 'referensi-big', 'garis-pantai-big', 'Garis Pantai BIG 50K', 'line', '#0EA5E9', 'anchor', 1, 5",
        ") v JOIN map_layer_categories c ON c.slug = v.cat;",
        "",
        "-- Bersihkan data sampel lama (non-target) agar tersisa tepat 5 gampong sasaran",
        "DELETE FROM map_features;",
        "DELETE FROM gampong_indicators;",
        "DELETE FROM gampong_sdg_parameters;",
        "DELETE FROM gampong_sdg_scores;",
        "DELETE FROM gampong_statistics;",
        "DELETE FROM evacuation_snapshots;",
        "DELETE FROM infrastructure_plans;",
        "DELETE FROM gampong;",
        "",
        "-- 5 Gampong Sasaran PKM Kota Langsa (koordinat Geuchik dari PEMERINTAHAN_PT_50K BIG)",
        "INSERT INTO gampong (kecamatan_id, kode_gampong, slug, nama, kategori, deskripsi, center_lat, center_lng, boundary_geojson, is_evacuation_hub, status)",
        "SELECT k.id, v.kode, v.slug, v.nama, v.kategori, v.deskripsi, v.lat, v.lng, v.geojson, v.hub, 'active' FROM (",
    ]

    gampong_defs = [
        ("117404", "1174042001", "gampong-sidodadi", "Gampong Sidodadi", "Titik Kumpul & Permukiman",
         "Gampong sasaran di Kecamatan Langsa Lama yang ditetapkan sebagai Titik Kumpul Evakuasi utama bencana banjir karena akses jalan kolektor yang baik dan elevasi relatif aman.",
         pts["sidodadi"][1], pts["sidodadi"][0], gampong_polygons["sidodadi"], 1),
        ("117404", "1174042002", "gampong-sidorejo", "Gampong Sidorejo", "Permukiman & Potensi Desa",
         "Gampong sasaran di Kecamatan Langsa Lama dengan kepadatan permukiman menengah, potensi UMKM pangan, serta jaringan drainase yang terhubung ke koridor evakuasi Sidodadi.",
         pts["sidorejo"][1], pts["sidorejo"][0], gampong_polygons["sidorejo"], 0),
        ("117404", "1174042003", "gampong-pondok-pabrik", "Gampong Pondok Pabrik", "Infrastruktur & Tata Ruang",
         "Gampong sasaran di Kecamatan Langsa Lama dengan aktivitas permukiman padat, fasilitas pendidikan/layanan, dan kebutuhan penataan drainase perkotaan.",
         pts["pondok-pabrik"][1], pts["pondok-pabrik"][0], gampong_polygons["pondok-pabrik"], 0),
        ("117404", "1174042004", "gampong-pondok-keumuning", "Gampong Pondok Keumuning", "Lingkungan & SDA",
         "Gampong sasaran di bagian barat Kecamatan Langsa Lama yang memiliki kawasan hijau, potensi pertanian/perkebunan, serta zona pemantauan kualitas air dan genangan.",
         pts["pondok-keumuning"][1], pts["pondok-keumuning"][0], gampong_polygons["pondok-keumuning"], 0),
        ("117402", "1174022003", "gampong-sungai-pauh", "Gampong Sungai Pauh (Area Matang Seulimeng & Kuala Langsa)", "Pesisir, Abrasi & Banjir Rob",
         "Fokus area perumahan Gampong Sungai Pauh di dekat Matang Seulimeng dan koridor menuju Kuala Langsa yang rentan terhadap pasang rob, genangan banjir, dan abrasi pesisir.",
         pts["sungai-pauh"][1], pts["sungai-pauh"][0], gampong_polygons["sungai-pauh"], 0),
    ]

    selects = []
    for idx, (kec, kode, slug, nama, kat, desk, lat, lng, gj, hub) in enumerate(gampong_defs):
        prefix = "    SELECT " if idx == 0 else "    UNION ALL SELECT "
        selects.append(
            f"{prefix}{sql_str(kec)} AS kec, {sql_str(kode)} AS kode, {sql_str(slug)} AS slug, {sql_str(nama)} AS nama, "
            f"{sql_str(kat)} AS kategori, {sql_str(desk)} AS deskripsi, {lat:.7f} AS lat, {lng:.7f} AS lng, "
            f"{sql_str(gj)} AS geojson, {hub} AS hub"
        )
    up_sql.extend(selects)
    up_sql.append(") v JOIN kecamatan k ON k.kode_kecamatan = v.kec;")
    up_sql.append("")

    # Seed Statistik Bulanan (Mei 2026 -> tahun=2026, bulan=5) & tahunan fallback
    up_sql.extend([
        "-- Statistik Utama Rekap Mei 2026 (tahun=2026, bulan=5)",
        "INSERT INTO gampong_statistics (gampong_id, tahun, bulan, luas_wilayah_km2, jumlah_penduduk, kepala_keluarga, garis_pantai_km, ekosistem_mangrove_ha, sumber_data)",
        "SELECT g.id, 2026, 5, v.luas, v.penduduk, v.kk, v.pantai, v.mangrove, 'Survei Lapangan PKM & BIG Mei 2026' FROM (",
        "    SELECT 'gampong-sidodadi' AS slug, 3.85 AS luas, 4120 AS penduduk, 1045 AS kk, 0.00 AS pantai, 6.50 AS mangrove",
        "    UNION ALL SELECT 'gampong-sidorejo', 2.95, 3680, 920, 0.00, 4.20",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 3.40, 4590, 1140, 0.00, 5.00",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 5.20, 2940, 745, 0.00, 14.80",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 4.65, 5180, 1295, 3.80, 74.50",
        ") v JOIN gampong g ON g.slug = v.slug;",
        "",
        "-- Skor SDGs Rekap Mei 2026 (lengkap 6 tujuan untuk seluruh 5 gampong sasaran)",
        "INSERT INTO gampong_sdg_scores (gampong_id, sdg_goal_id, tahun, bulan, score, score_source, notes)",
        "SELECT g.id, sg.id, 2026, 5, v.score, v.src, v.notes FROM (",
        "    SELECT 'gampong-sidodadi' AS gs, 'SDG-01' AS sc, 78.00 AS score, 'calculated' AS src, 'Dihitung dari parameter bantuan sosial & UMKM Mei 2026' AS notes",
        "    UNION ALL SELECT 'gampong-sidodadi', 'SDG-02', 75.00, 'manual', 'Ketahanan pangan keluarga dan lumbung gampong'",
        "    UNION ALL SELECT 'gampong-sidodadi', 'SDG-03', 82.00, 'manual', 'Siaga kesehatan & posko titik kumpul evakuasi'",
        "    UNION ALL SELECT 'gampong-sidodadi', 'SDG-06', 80.00, 'calculated', 'Akses air bersih layak dan sanitasi sehat'",
        "    UNION ALL SELECT 'gampong-sidodadi', 'SDG-08', 74.00, 'manual', 'Pertumbuhan usaha mikro & koperasi gampong'",
        "    UNION ALL SELECT 'gampong-sidodadi', 'SDG-14', 70.00, 'manual', 'Perlindungan sempadan sungai & ruang terbuka hijau'",
        "    UNION ALL SELECT 'gampong-sidorejo', 'SDG-01', 74.00, 'calculated', 'Pendataan keluarga penerima manfaat Mei 2026'",
        "    UNION ALL SELECT 'gampong-sidorejo', 'SDG-02', 77.00, 'manual', 'Ketersediaan pangan rumah tangga & UMKM kuliner'",
        "    UNION ALL SELECT 'gampong-sidorejo', 'SDG-03', 79.00, 'manual', 'Layanan posyandu dan sanitasi lingkungan'",
        "    UNION ALL SELECT 'gampong-sidorejo', 'SDG-06', 76.00, 'calculated', 'Akses air bersih PDAM & sumur terlindung'",
        "    UNION ALL SELECT 'gampong-sidorejo', 'SDG-08', 73.00, 'manual', 'Penguatan usaha mikro dan jasa warga'",
        "    UNION ALL SELECT 'gampong-sidorejo', 'SDG-14', 68.00, 'manual', 'Pengelolaan saluran air menuju alur sungai'",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'SDG-01', 75.00, 'calculated', 'Program pemberdayaan keluarga perkotaan'",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'SDG-02', 74.00, 'manual', 'Stabilitas pasokan pangan pasar lokal'",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'SDG-03', 77.00, 'manual', 'Layanan kesehatan dasar & mitigasi genangan'",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'SDG-06', 73.00, 'calculated', 'Kualitas sanitasi & normalisasi drainase'",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'SDG-08', 79.00, 'manual', 'Sentra perdagangan & jasa Langsa Lama'",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'SDG-14', 67.00, 'manual', 'Pengurangan limbah domestik ke badan air'",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'SDG-01', 72.00, 'calculated', 'Pendampingan kelompok tani & ekonomi desa'",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'SDG-02', 81.00, 'manual', 'Lahan pertanian & kebun produktif'",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'SDG-03', 76.00, 'manual', 'Kesehatan ibu-anak dan lingkungan bersih'",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'SDG-06', 78.00, 'calculated', 'Sumber air bersih wilayah hulu terjaga'",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'SDG-08', 71.00, 'manual', 'Diversifikasi hasil kebun & UMKM desa'",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'SDG-14', 75.00, 'manual', 'Konservasi vegetasi penyangga & SDA'",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'SDG-01', 67.50, 'calculated', 'Pendataan keluarga nelayan & perumahan pesisir'",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'SDG-02', 71.00, 'manual', 'Kemandirian pangan pesisir & hasil tambak'",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'SDG-03', 66.00, 'manual', 'Risiko penyakit pasca banjir rob masih perlu mitigasi'",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'SDG-06', 64.00, 'calculated', 'Kualitas air sumur dangkal terdampak intrusi rob'",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'SDG-08', 72.00, 'manual', 'Ekonomi perikanan & olahan laut dekat Kuala Langsa'",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'SDG-14', 69.00, 'manual', 'Program rehabilitasi sabuk mangrove & mitigasi abrasi'",
        ") v JOIN gampong g ON g.slug = v.gs JOIN sdg_goals sg ON sg.code = v.sc;",
        "",
        "-- Parameter Manual Input SDGs (Mei 2026)",
        "INSERT INTO gampong_sdg_parameters (gampong_id, sdg_goal_id, tahun, bulan, param_name, param_value, target_value, unit, notes, sort_order)",
        "SELECT g.id, sg.id, 2026, 5, v.pname, v.pval, v.tval, v.unit, v.notes, v.ord FROM (",
        "    SELECT 'gampong-sidodadi' AS gs, 'SDG-01' AS sc, 'KK penerima bantuan tepat sasaran' AS pname, 156.00 AS pval, 200.00 AS tval, 'KK' AS unit, 'Validasi perangkat gampong Mei 2026' AS notes, 1 AS ord",
        "    UNION ALL SELECT 'gampong-sidodadi', 'SDG-06', 'Rumah tangga akses air bersih & jamban sehat', 836.00, 1045.00, 'KK', 'Survei sanitasi Mei 2026', 1",
        "    UNION ALL SELECT 'gampong-sidorejo', 'SDG-01', 'Keluarga terdata program pemberdayaan UMKM', 148.00, 200.00, 'KK', 'Rekap bulanan Sidorejo Mei 2026', 1",
        "    UNION ALL SELECT 'gampong-sidorejo', 'SDG-06', 'Rumah tangga akses air bersih layak', 700.00, 920.00, 'KK', 'Survei sanitasi Mei 2026', 1",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'SDG-01', 'KK peserta jaminan sosial desa', 150.00, 200.00, 'KK', 'Rekap bulanan Pondok Pabrik Mei 2026', 1",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'SDG-06', 'Rumah tangga bebas genangan drainase', 832.00, 1140.00, 'KK', 'Survei sanitasi Mei 2026', 1",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'SDG-01', 'Kelompok tani penerima modal produktif', 72.00, 100.00, 'Kelompok', 'Rekap bulanan Pondok Keumuning Mei 2026', 1",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'SDG-06', 'Rumah tangga sumber air bersih terlindung', 581.00, 745.00, 'KK', 'Survei air bersih Mei 2026', 1",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'SDG-01', 'Keluarga pesisir terdampak rob terdata bantuan', 135.00, 200.00, 'KK', 'Area perumahan dekat Matang Seulimeng & Kuala Langsa', 1",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'SDG-06', 'Rumah tangga bebas intrusi air payau', 829.00, 1295.00, 'KK', 'Uji kualitas air sumur Mei 2026', 1",
        ") v JOIN gampong g ON g.slug = v.gs JOIN sdg_goals sg ON sg.code = v.sc;",
        "",
        "-- Indikator Kunci (Mei 2026 - lengkap untuk seluruh 5 gampong)",
        "INSERT INTO gampong_indicators (gampong_id, tahun, bulan, code, label, value_numeric, unit, color_key, sort_order)",
        "SELECT g.id, 2026, 5, v.code, v.label, v.val, '%', v.ck, v.ord FROM (",
        "    SELECT 'gampong-sidodadi' AS gs, 'kesiapan_titik_kumpul' AS code, 'Kesiapan Titik Kumpul Evakuasi' AS label, 88.00 AS val, 'green' AS ck, 1 AS ord",
        "    UNION ALL SELECT 'gampong-sidodadi', 'kelayakan_drainase', 'Kapasitas Drainase Primer', 74.00, 'blue', 2",
        "    UNION ALL SELECT 'gampong-sidodadi', 'kualitas_air_bersih', 'Kualitas Air Layak Konsumsi', 80.00, 'green', 3",
        "    UNION ALL SELECT 'gampong-sidorejo', 'potensi_umkm_desa', 'Aktivitas Potensi Ekonomi Desa', 75.00, 'blue', 1",
        "    UNION ALL SELECT 'gampong-sidorejo', 'akses_evakuasi_sidodadi', 'Konektivitas Jalur ke Sidodadi', 86.00, 'green', 2",
        "    UNION ALL SELECT 'gampong-sidorejo', 'kualitas_air_bersih', 'Kualitas Air Permukiman', 76.00, 'blue', 3",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'infrastruktur_jalan', 'Kelayakan Jalur Evakuasi Jalan', 81.00, 'green', 1",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'risiko_genangan_sedang', 'Risiko Genangan Drainase', 45.00, 'amber', 2",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'tata_ruang_permukiman', 'Kepatuhan Tata Ruang', 72.00, 'blue', 3",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'daya_dukung_lingkungan', 'Daya Dukung Lingkungan & SDA', 84.00, 'green', 1",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'kualitas_air_hulu', 'Kualitas Air Baku Hulu', 82.00, 'green', 2",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'potensi_pertanian', 'Potensi Lahan Produktif Desa', 79.00, 'blue', 3",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'kerentanan_abrasi_rob', 'Paparan Abrasi & Banjir Rob', 76.00, 'red', 1",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'tutupan_mangrove', 'Tutupan Sabuk Mangrove', 58.00, 'green', 2",
        "    UNION ALL SELECT 'gampong-sungai-pauh', 'kualitas_air_sumur', 'Kualitas Air Permukiman', 62.00, 'amber', 3",
        ") v JOIN gampong g ON g.slug = v.gs;",
        "",
        "-- Fitur Peta: Titik Geuchik/Titik Kumpul + Identifikasi Kedalaman + Contoh Kotak Abrasi + Ekstrak Vektor BIG 50K",
    ])

    feature_rows = [
        ("titik-kumpul-evakuasi", "gampong-sidodadi", "Titik Kumpul Evakuasi Utama — Gampong Sidodadi",
         "Lokasi pusat kumpul evakuasi bencana banjir Kota Langsa dengan kapasitas halaman luas & akses jalan utama.",
         "Point", pts["sidodadi"][1], pts["sidodadi"][0],
         json.dumps({"type": "Point", "coordinates": [round(pts["sidodadi"][0], 6), round(pts["sidodadi"][1], 6)]}, separators=(",", ":")),
         json.dumps({
             "domain": "evakuasi", "status": "Siaga / Aman", "level_bahaya": "Rendah", "kedalaman_cm": 5,
             "is_evacuation_hub": True,
             "parameter": [{"label": "Kapasitas Tampung", "nilai": "1.200 Jiwa"}, {"label": "Elevasi Relatif", "nilai": "+4.8 m dpl"}, {"label": "Akses Jalan", "nilai": "Aspal 2 Arah"}],
             "rekomendasi": "Jaga kesiapan logistik posko, penerangan darurat, dan rambu arah menuju Kantor Geuchik Sidodadi."
         }, separators=(",", ":")), "2026-05-20"),
        ("risiko-banjir", "gampong-sungai-pauh", "Titik Identifikasi Kedalaman Perumahan Sungai Pauh",
         "Pemantauan kedalaman genangan banjir & pasang rob di permukiman Sungai Pauh dekat batas Matang Seulimeng.",
         "Point", 4.4818000, 97.9776000,
         json.dumps({"type": "Point", "coordinates": [97.9776, 4.4818]}, separators=(",", ":")),
         json.dumps({
             "domain": "kebencanaan", "status": "Waspada Genangan Tinggi", "level_bahaya": "Tinggi", "kedalaman_cm": 75,
             "parameter": [{"label": "Kedalaman Puncak", "nilai": "75 cm"}, {"label": "Durasi Genangan", "nilai": "4-6 Jam"}, {"label": "Arah Evakuasi", "nilai": "Titik Kumpul Sidodadi"}],
             "rekomendasi": "Prioritaskan pompa drainase dan arahkan warga rentan ke titik kumpul Gampong Sidodadi."
         }, separators=(",", ":")), "2026-05-20"),
        ("risiko-abrasi", "gampong-sungai-pauh", "Kotak Area Abrasi Koridor Sungai Pauh — Kuala Langsa",
         "Area abrasi pantai dan tebing alur sungai yang ditandai Admin untuk pemantauan berkala.",
         "Polygon", None, None,
         json.dumps({"type": "Polygon", "coordinates": [[[97.9840, 4.4920], [97.9970, 4.4920], [97.9970, 4.5020], [97.9840, 4.5020], [97.9840, 4.4920]]]}, separators=(",", ":")),
         json.dumps({
             "draw_mode": "rectangle", "domain": "kebencanaan", "tingkat_abrasi": "Tinggi", "kedalaman_cm": 110, "periode_bulan": "2026-05"
         }, separators=(",", ":")), "2026-05-20"),
        ("titik-pantau-kualitas-air", "gampong-pondok-keumuning", "Titik Pantau Kualitas Air & Kedalaman Pondok Keumuning",
         "Pengukuran kedalaman saluran air baku dan pH lingkungan sekitar kawasan perkebunan Pondok Keumuning.",
         "Point", pts["pondok-keumuning"][1], pts["pondok-keumuning"][0],
         json.dumps({"type": "Point", "coordinates": [round(pts["pondok-keumuning"][0], 6), round(pts["pondok-keumuning"][1], 6)]}, separators=(",", ":")),
         json.dumps({
             "domain": "lingkungan-sda", "status": "Kualitas Baik", "level_bahaya": "Rendah", "kedalaman_cm": 22,
             "parameter": [{"label": "Kedalaman Saluran", "nilai": "22 cm"}, {"label": "pH Air", "nilai": "7.1"}, {"label": "Kekeruhan", "nilai": "Rendah"}],
             "rekomendasi": "Pertahankan sempadan vegetasi penyangga untuk menjaga debit air bersih."
         }, separators=(",", ":")), "2026-05-19"),
        ("infrastruktur", "gampong-pondok-pabrik", "Pos Pantau Drainase & Tata Ruang Pondok Pabrik",
         "Simpul drainase perkotaan dan infrastruktur jalan penghubung menuju Sidorejo & Sidodadi.",
         "Point", pts["pondok-pabrik"][1], pts["pondok-pabrik"][0],
         json.dumps({"type": "Point", "coordinates": [round(pts["pondok-pabrik"][0], 6), round(pts["pondok-pabrik"][1], 6)]}, separators=(",", ":")),
         json.dumps({
             "domain": "infrastruktur", "status": "Perlu Normalisasi", "level_bahaya": "Sedang", "kedalaman_cm": 40,
             "parameter": [{"label": "Kedalaman Luapan", "nilai": "40 cm"}, {"label": "Lebar Saluran", "nilai": "1.8 m"}],
             "rekomendasi": "Jadwalkan pengerukan sedimen berkala dan penambahan gorong-gorong box culvert."
         }, separators=(",", ":")), "2026-05-18"),
        ("infrastruktur", "gampong-sidorejo", "Simpul Potensi Desa & Jalur Penghubung Sidorejo",
         "Pusat layanan warga Sidorejo yang terhubung langsung ke Titik Kumpul Evakuasi Gampong Sidodadi.",
         "Point", pts["sidorejo"][1], pts["sidorejo"][0],
         json.dumps({"type": "Point", "coordinates": [round(pts["sidorejo"][0], 6), round(pts["sidorejo"][1], 6)]}, separators=(",", ":")),
         json.dumps({
             "domain": "potensi-desa", "status": "Aman / Lancar", "level_bahaya": "Rendah", "kedalaman_cm": 15,
             "parameter": [{"label": "Kedalaman Genangan", "nilai": "15 cm"}, {"label": "Jarak ke Titik Kumpul", "nilai": "0.35 km"}],
             "rekomendasi": "Pasang papan informasi Sisfor & penunjuk rute evakuasi menuju Sidodadi."
         }, separators=(",", ":")), "2026-05-18"),
    ]

    for nama, gtype, lat, lng, gj, props in kec_features:
        feature_rows.append(("batas-kecamatan-big", None, nama, "Batas administrasi kecamatan dari BIG 1:50.000", gtype, lat, lng, gj, json.dumps(props, separators=(",", ":")), "2026-05-01"))
    for nama, gtype, lat, lng, gj, props in pemuk_features:
        feature_rows.append(("permukiman-big", None, nama, "Poligon permukiman hasil ekstrak BIG 1:50.000", gtype, lat, lng, gj, json.dumps(props, separators=(",", ":")), "2026-05-01"))
    for nama, gtype, lat, lng, gj, props in jalan_features:
        feature_rows.append(("jaringan-jalan-big", None, nama, "Segmen jalan dari BIG 1:50.000", gtype, lat, lng, gj, json.dumps(props, separators=(",", ":")), "2026-05-01"))
    for nama, gtype, lat, lng, gj, props in sungai_features:
        feature_rows.append(("sungai-alur-big", None, nama, "Jaringan sungai dan alur dari BIG 1:50.000", gtype, lat, lng, gj, json.dumps(props, separators=(",", ":")), "2026-05-01"))
    for nama, gtype, lat, lng, gj, props in pantai_features:
        feature_rows.append(("garis-pantai-big", None, nama, "Garis pantai pesisir dari BIG 1:50.000", gtype, lat, lng, gj, json.dumps(props, separators=(",", ":")), "2026-05-01"))

    # Batch insert map_features per 50 rows
    batch_size = 50
    for i in range(0, len(feature_rows), batch_size):
        chunk = feature_rows[i : i + batch_size]
        up_sql.append("INSERT INTO map_features (layer_id, gampong_id, nama, deskripsi, geometry_type, latitude, longitude, geojson_geometry, properties_json, recorded_at)")
        up_sql.append("SELECT l.id, g.id, v.nama, v.deskripsi, v.gtype, v.lat, v.lng, v.geojson, v.props, v.rec FROM (")
        for j, (lslug, gslug, nama, desk, gtype, lat, lng, gj, props, rec) in enumerate(chunk):
            pref = "    SELECT " if j == 0 else "    UNION ALL SELECT "
            gsql = sql_str(gslug) if gslug else "NULL"
            latsql = f"{lat:.7f}" if lat is not None else "NULL"
            lngsql = f"{lng:.7f}" if lng is not None else "NULL"
            up_sql.append(
                f"{pref}{sql_str(lslug)} AS ls, {gsql} AS gs, {sql_str(nama)} AS nama, {sql_str(desk)} AS deskripsi, "
                f"{sql_str(gtype)} AS gtype, {latsql} AS lat, {lngsql} AS lng, {sql_str(gj)} AS geojson, "
                f"{sql_str(props)} AS props, {sql_str(rec)} AS rec"
            )
        up_sql.append(") v JOIN map_layers l ON l.slug = v.ls LEFT JOIN gampong g ON g.slug = v.gs;")
        up_sql.append("")

    # Contoh Snapshot Lokasi Evakuasi & Rencana Infrastruktur
    up_sql.extend([
        "-- Contoh Snapshot Lokasi Evakuasi (AHC kelas bahaya fleksibel sambil menunggu finalisasi dosen)",
        "INSERT INTO evacuation_snapshots (gampong_id, nama_lokasi, asal_lat, asal_lng, tujuan_nama, tujuan_lat, tujuan_lng, ahc_hazard_level, ahc_parameters_json, route_geojson, kedalaman_cm, periode_bulan, catatan)",
        "SELECT g.id, v.nama_lokasi, v.alat, v.alng, v.tujuan, v.tlat, v.tlng, v.ahc, v.ahc_json, v.rgeo, v.kedalaman, v.per, v.cat FROM (",
        f"    SELECT 'gampong-sungai-pauh' AS gs, 'Perumahan Sungai Pauh (Dekat Matang Seulimeng)' AS nama_lokasi, 4.4818000 AS alat, 97.9776000 AS alng, 'Titik Kumpul Utama Gampong Sidodadi' AS tujuan, {pts['sidodadi'][1]:.7f} AS tlat, {pts['sidodadi'][0]:.7f} AS tlng, 'tinggi' AS ahc, '{{\"metode\":\"AHC (menunggu kalibrasi dosen)\",\"kedalaman_cm\":75,\"jarak_sungai_m\":120}}' AS ahc_json, '{{\"type\":\"LineString\",\"coordinates\":[[97.9776,4.4818],[97.9740,4.4720],[97.9680,4.4617]]}}' AS rgeo, 75.00 AS kedalaman, '2026-05' AS per, 'Prioritas evakuasi lansia & anak saat pasang rob + hujan lebat.' AS cat",
        f"    UNION ALL SELECT 'gampong-pondok-pabrik', 'Zona Genangan Tengah Pondok Pabrik', 4.4648493, 97.9634915, 'Titik Kumpul Utama Gampong Sidodadi', {pts['sidodadi'][1]:.7f}, {pts['sidodadi'][0]:.7f}, 'sedang', '{{\"metode\":\"AHC (menunggu kalibrasi dosen)\",\"kedalaman_cm\":40,\"jarak_sungai_m\":340}}', '{{\"type\":\"LineString\",\"coordinates\":[[97.9635,4.4648],[97.9680,4.4617]]}}', 40.00, '2026-05', 'Jalur evakuasi cepat lewat jalan kolektor ke Kantor Geuchik Sidodadi.'",
        ") v LEFT JOIN gampong g ON g.slug = v.gs;",
        "",
        "-- Database Rencana Infrastruktur & Tata Ruang ke Depan",
        "INSERT INTO infrastructure_plans (gampong_id, nama_rencana, kategori, status_rencana, tahun_target, bulan_target, estimasi_biaya, latitude, longitude, deskripsi)",
        "SELECT g.id, v.nama, v.kat, v.st, v.th, v.bl, v.biaya, v.lat, v.lng, v.desk FROM (",
        "    SELECT 'gampong-sungai-pauh' AS gs, 'Pembangunan Tanggul Penahan Abrasi & Pintu Air Rob' AS nama, 'Penahan Abrasi' AS kat, 'prioritas' AS st, 2027 AS th, 3 AS bl, 1450000000.00 AS biaya, 4.4865000 AS lat, 97.9825000 AS lng, 'Pengamanan kawasan perumahan Sungai Pauh dekat Matang Seulimeng & alur Kuala Langsa dari pasang rob.' AS desk",
        "    UNION ALL SELECT 'gampong-sidodadi', 'Penguatan Fasilitas Posko & Gudang Logistik Titik Kumpul', 'Jalur & Titik Evakuasi', 'perencanaan', 2026, 11, 420000000.00, 4.4616536, 97.9679661, 'Penambahan shelter semi-permanen, solar backup, dan rambu jalur evakuasi.'",
        "    UNION ALL SELECT 'gampong-pondok-pabrik', 'Normalisasi Saluran Drainase & Box Culvert Koridor Utama', 'Drainase & Banjir', 'diusulkan', 2027, 5, 680000000.00, 4.4648493, 97.9634915, 'Mengurangi genangan hingga 40 cm pada puncak musim hujan.'",
        "    UNION ALL SELECT 'gampong-sidorejo', 'Pemasangan Penerangan & Penunjuk Arah Rute Evakuasi', 'Jalur & Titik Evakuasi', 'berjalan', 2026, 8, 175000000.00, 4.4637181, 97.9699759, 'Integrasi papan informasi Sisfor dan rambu aman menuju Sidodadi.'",
        "    UNION ALL SELECT 'gampong-pondok-keumuning', 'Pembangunan Sumur Resapan & Penataan Ruang Hijau Hulu', 'Lingkungan & SDA', 'diusulkan', 2027, 2, 310000000.00, 4.4642054, 97.9433226, 'Menjaga cadangan air bersih sekaligus menahan limpasan permukaan.'",
        ") v JOIN gampong g ON g.slug = v.gs;",
    ])

    down_sql = [
        "-- 0005_target_5_gampong_seed.down.sql",
        "DELETE FROM infrastructure_plans;",
        "DELETE FROM evacuation_snapshots;",
        "DELETE FROM map_features;",
        "DELETE FROM gampong_indicators;",
        "DELETE FROM gampong_sdg_parameters;",
        "DELETE FROM gampong_sdg_scores;",
        "DELETE FROM gampong_statistics;",
        "DELETE FROM gampong;",
        "DELETE FROM map_layers WHERE slug IN ('titik-kumpul-evakuasi','batas-kecamatan-big','permukiman-big','jaringan-jalan-big','sungai-alur-big','garis-pantai-big');",
        "DELETE FROM map_layer_categories WHERE slug IN ('evakuasi-titik-kumpul','referensi-big');",
        "DELETE rp FROM role_permissions rp JOIN permissions p ON p.id = rp.permission_id WHERE p.code IN ('evacuation:write','infrastructure:write');",
        "DELETE FROM permissions WHERE code IN ('evacuation:write','infrastructure:write');",
    ]

    (MIG_DIR / "0005_target_5_gampong_seed.up.sql").write_text("\n".join(up_sql) + "\n", encoding="utf-8")
    (MIG_DIR / "0005_target_5_gampong_seed.down.sql").write_text("\n".join(down_sql) + "\n", encoding="utf-8")
    print(f"Generated 0005 migration with {len(feature_rows)} map features from BIG shapefiles.")


if __name__ == "__main__":
    main()
