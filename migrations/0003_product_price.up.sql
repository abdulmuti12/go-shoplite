ALTER TABLE `product` ADD COLUMN `price` BIGINT NOT NULL DEFAULT 0 COMMENT 'harga jual (dalam rupiah)' AFTER `stock`;
