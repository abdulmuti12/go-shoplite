CREATE TABLE IF NOT EXISTS emsifa_regions (
  id BIGINT UNSIGNED NOT NULL PRIMARY KEY,
  code VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  parent_id BIGINT UNSIGNED NOT NULL,
  level TINYINT UNSIGNED NOT NULL,
  name VARCHAR(255) NOT NULL,
  postal_code CHAR(5) CHARACTER SET ascii COLLATE ascii_bin NULL,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  UNIQUE KEY uq_emsifa_regions_code (code),
  KEY ix_emsifa_regions_children (parent_id, level, active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
