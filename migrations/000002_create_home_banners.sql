CREATE TABLE IF NOT EXISTS home_banners (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    button_label VARCHAR(50) NULL DEFAULT 'Download Dokumen',
    document_url VARCHAR(500) NULL,
    background_image VARCHAR(255) NULL,
    is_active TINYINT UNSIGNED NOT NULL DEFAULT 0,
    created_by VARCHAR(50) NULL,
    updated_by VARCHAR(50) NULL,
    created_at TIMESTAMP NULL,
    updated_at TIMESTAMP NULL,

    CONSTRAINT chk_home_banners_is_active CHECK (is_active IN (0, 1))
);

CREATE UNIQUE INDEX uq_home_banners_single_active ON home_banners (is_active) WHERE is_active = 1;
CREATE INDEX idx_home_banners_list ON home_banners (is_active DESC, updated_at DESC, id DESC);