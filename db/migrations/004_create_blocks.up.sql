-- Migration: 004_create_blocks.up.sql
-- Create blocks table

CREATE TABLE IF NOT EXISTS blocks (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    afdeling_id BIGINT UNSIGNED NOT NULL,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    area_ha DECIMAL(10,2) NOT NULL DEFAULT 0,
    planting_year SMALLINT UNSIGNED NULL,
    variety VARCHAR(100) NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'TBM',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_blocks_afdeling_code (afdeling_id, code),
    INDEX idx_blocks_afdeling_id (afdeling_id),
    INDEX idx_blocks_is_active (is_active),
    INDEX idx_blocks_status (status),
    INDEX idx_blocks_deleted_at (deleted_at),
    CONSTRAINT fk_blocks_afdeling FOREIGN KEY (afdeling_id) REFERENCES afdelings (id) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
