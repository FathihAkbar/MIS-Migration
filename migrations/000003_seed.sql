-- Seed home_banners
INSERT INTO home_banners
(title, description, button_label, document_url, background_image, is_active, created_by, created_at, updated_at)
VALUES
('Ketentuan Penyediaan Data\nPerusahaan',
'Seluruh proses permintaan, penyediaan, dan pertukaran data wajib mengikuti Surat Edaran Nomor 65/SE. Silakan pelajari panduan sebelum mengajukan permintaan data.',
'Download Dokumen',
'https://drive.google.com/file/d/1aXgoI3ctIhMr8dWQXSlLBw01uD85gg3T/view',
NULL, 1, NULL, NOW(), NOW());

-- Seed announcements
INSERT INTO announcements
(tag_type, title, description, published_at, is_active, sort_order, created_by, created_at, updated_at)
VALUES
('penting', 'Maintenance Sistem', 'Sistem MIS akan maintenance pada pukul 22.00 - 24.00 WIB.', '2026-12-01', 1, 1, NULL, NOW(), NOW()),
('info', 'Menu Baru', 'Menu laporan kinerja mikro sudah tersedia.', '2026-11-28', 1, 2, NULL, NOW(), NOW()),
('update', 'Update Dashboard', 'Tampilan dashboard kinerja diperbarui.', '2026-11-25', 0, 3, NULL, NOW(), NOW());