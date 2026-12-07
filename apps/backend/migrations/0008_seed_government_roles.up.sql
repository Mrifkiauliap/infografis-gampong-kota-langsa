-- 0008_seed_government_roles.up.sql
-- Seed tambahan peran instansi pemerintahan Kota Langsa (staff-pemerintah, petugas, perangkat-gampong)
-- serta perapian deskripsi peran bawaan secara idempoten.

UPDATE roles
SET description = 'Akses penuh seluruh sistem termasuk manajemen pengguna, peran, dan hak akses'
WHERE slug = 'admin';

UPDATE roles
SET description = 'Mengelola data gampong, statistik, fitur peta, evakuasi, infrastruktur, dan import dataset'
WHERE slug = 'operator';

UPDATE roles
SET description = 'Peninjau baca-saja untuk peta interaktif, infografis, dan capaian SDGs 5 gampong'
WHERE slug = 'viewer';

INSERT IGNORE INTO roles (slug, name, description, is_system) VALUES
('staff-pemerintah', 'Staf Pemerintah Kota', 'Verifikasi data wilayah, kelola hierarki indikator, digitasi peta, evakuasi, dan rencana infrastruktur', 0),
('petugas', 'Petugas Lapangan', 'Survei lapangan, digitasi peta (poligon/pinpoint/garis), input statistik/SDGs, snapshot evakuasi, dan rencana infrastruktur', 0),
('perangkat-gampong', 'Perangkat Gampong', 'Pembaruan profil, statistik, SDGs bulanan, galeri, dan pencatatan fitur lapangan tingkat gampong', 0);

-- Pastikan role admin selalu memiliki semua permission
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.slug = 'admin';

-- Staf Pemerintah Kota: verifikasi & pengelolaan lintas modul tanpa manajemen akun/RBAC
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN (
    'map:read',
    'gampong:read_draft',
    'gampong:write',
    'layers:manage',
    'features:write',
    'evacuation:write',
    'infrastructure:write',
    'imports:run'
)
WHERE r.slug = 'staff-pemerintah';

-- Petugas Lapangan: digitasi peta, survei gampong, evakuasi, infrastruktur, & import
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN (
    'map:read',
    'gampong:read_draft',
    'gampong:write',
    'features:write',
    'evacuation:write',
    'infrastructure:write',
    'imports:run'
)
WHERE r.slug = 'petugas';

-- Perangkat Gampong: pembaruan profil gampong, SDGs bulanan, titik fitur, & snapshot evakuasi
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN (
    'map:read',
    'gampong:read_draft',
    'gampong:write',
    'features:write',
    'evacuation:write'
)
WHERE r.slug = 'perangkat-gampong';
