-- ================================================
-- Script migrasi data dari MySQL lama ke MySQL baru
-- Jalankan di MySQL BARU setelah tabel sudah dibuat
-- ================================================

-- Step 1: Set timezone
SET time_zone = 'Asia/Jakarta';

-- Step 2: Import data announcements dari MySQL lama
-- Jalankan dulu di MySQL LAMA untuk export:
-- SELECT id, tag_type, title, description, published_at,
--        is_active, sort_order, created_by, created_at, updated_at
-- FROM announcements
-- INTO OUTFILE '/tmp/announcements.csv'
-- FIELDS TERMINATED BY ','
-- ENCLOSED BY '"'
-- LINES TERMINATED BY '\n';

-- Step 3: Import ke MySQL baru
-- LOAD DATA INFILE '/tmp/announcements.csv'
-- INTO TABLE announcements
-- FIELDS TERMINATED BY ','
-- ENCLOSED BY '"'
-- LINES TERMINATED BY '\n'
-- (id, tag_type, title, description, published_at,
--  is_active, sort_order, created_by, created_at, updated_at);

-- Step 4: Import data home_banners dari MySQL lama
-- SELECT id, title, description, button_label, document_url,
--        background_image, is_active, created_by, updated_by,
--        created_at, updated_at
-- FROM home_banners
-- INTO OUTFILE '/tmp/home_banners.csv'
-- FIELDS TERMINATED BY ','
-- ENCLOSED BY '"'
-- LINES TERMINATED BY '\n';

-- Step 5: Import ke MySQL baru
-- LOAD DATA INFILE '/tmp/home_banners.csv'
-- INTO TABLE home_banners
-- FIELDS TERMINATED BY ','
-- ENCLOSED BY '"'
-- LINES TERMINATED BY '\n'
-- (id, title, description, button_label, document_url,
--  background_image, is_active, created_by, updated_by,
--  created_at, updated_at);

-- Step 6: Validasi jumlah baris
SELECT 'announcements' AS tbl, COUNT(*) AS total FROM announcements
UNION ALL
SELECT 'home_banners', COUNT(*) FROM home_banners;

-- Step 7: Validasi banner aktif (harus 0 atau 1)
SELECT COUNT(*) AS jumlah_banner_aktif FROM home_banners WHERE is_active = 1;

-- Step 8: Copy file gambar
-- Copy semua file dari folder lama ke UPLOAD_DIR service Go
-- Contoh di Windows:
-- xcopy "C:\laragon\www\old-app\public\images\home-banner\*" "C:\mis-content-service\uploads\" /E /I