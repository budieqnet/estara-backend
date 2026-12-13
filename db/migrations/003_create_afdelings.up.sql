-- Migration: 003_create_afdelings.up.sql
-- Create afdelings table

CREATE TABLE IF NOT EXISTS afdelings (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    estate_id BIGINT UNSIGNED NOT NULL,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_afdelings_estate_code (estate_id, code),
    INDEX idx_afdelings_estate_id (estate_id),
    INDEX idx_afdelings_is_active (is_active),
    INDEX idx_afdelings_deleted_at (deleted_at),
    CONSTRAINT fk_afdelings_estate FOREIGN KEY (estate_id) REFERENCES estates (id) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
