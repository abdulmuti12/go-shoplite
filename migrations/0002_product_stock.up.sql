ALTER TABLE `product` ADD COLUMN `stock` INT NOT NULL DEFAULT 0 COMMENT 'jumlah stok fisik' AFTER `description`;
