-- 0008_seed_government_roles.down.sql
-- Menghapus role_permissions dan peran instansi tambahan (aman bila belum dipakai user).

DELETE rp
FROM role_permissions rp
JOIN roles r ON r.id = rp.role_id
WHERE r.slug IN ('staff-pemerintah', 'petugas', 'perangkat-gampong');

DELETE FROM roles
WHERE slug IN ('staff-pemerintah', 'petugas', 'perangkat-gampong')
  AND is_system = 0;
