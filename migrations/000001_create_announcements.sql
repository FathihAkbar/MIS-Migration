CREATE TABLE IF NOT EXISTS announcements (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    tag_type VARCHAR(10) NOT NULL DEFAULT 'info',
    title VARCHAR(150) NOT NULL,
    description TEXT NOT NULL,
    published_at DATE NOT NULL,
    is_active TINYINT UNSIGNED NOT NULL DEFAULT 1,
    sort_order INT NOT NULL DEFAULT 0,
    created_by BIGINT NULL,
    created_at TIMESTAMP NULL,
    updated_at TIMESTAMP NULL,

    CONSTRAINT chk_tag_type CHECK (tag_type IN ('penting', 'info', 'update')),
    CONSTRAINT chk_is_active CHECK (is_active IN (0, 1))
);

CREATE INDEX idx_active_published ON announcements (is_active, published_at);
CREATE INDEX idx_announcements_sort ON announcements (sort_order ASC, published_at DESC, id DESC);