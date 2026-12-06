ALTER TABLE `order` MODIFY `id_product` BIGINT NOT NULL, MODIFY `customer_id` BIGINT NOT NULL;
ALTER TABLE `transaction` MODIFY `order_id` BIGINT NOT NULL, MODIFY `address_id` BIGINT NOT NULL;

CREATE TABLE IF NOT EXISTS `customer_checkouts` (
  `customer_id` BIGINT UNSIGNED NOT NULL,
  `request_id` CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `request_hash` CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `transaction_id` BIGINT UNSIGNED NOT NULL,
  `receipt_json` JSON NOT NULL,
  PRIMARY KEY (`customer_id`, `request_id`),
  UNIQUE KEY `uq_customer_checkouts_transaction` (`transaction_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
