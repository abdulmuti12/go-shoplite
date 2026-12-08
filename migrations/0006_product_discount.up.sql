ALTER TABLE `product`
  ADD COLUMN `discount_percent` DECIMAL(5,2) NOT NULL DEFAULT 0.00,
  ADD CONSTRAINT `product_discount_percent_range` CHECK (`discount_percent` BETWEEN 0 AND 100);
