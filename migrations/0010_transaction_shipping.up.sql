ALTER TABLE `transaction`
  ADD COLUMN `shipping_cost` BIGINT NOT NULL DEFAULT 0 AFTER `total_payment`,
  ADD COLUMN `shipping_courier` VARCHAR(100) NOT NULL DEFAULT '' AFTER `shipping_cost`,
  ADD COLUMN `shipping_service` VARCHAR(100) NOT NULL DEFAULT '' AFTER `shipping_courier`,
  ADD COLUMN `shipping_service_name` VARCHAR(100) NOT NULL DEFAULT '' AFTER `shipping_service`,
  ADD COLUMN `shipping_etd` VARCHAR(100) NOT NULL DEFAULT '' AFTER `shipping_service_name`;

CREATE OR REPLACE VIEW checkout_payments AS
SELECT t.id, t.transaction_code, t.order_id, t.address_id, t.note, t.shipping_cost, t.shipping_courier,
  t.shipping_service, t.shipping_service_name, t.shipping_etd, t.created_at, t.updated_at,
  CAST(COALESCE(g.total_payment,t.total_payment) AS SIGNED) AS total_payment,
  CAST(COALESCE(g.amount_waiting, IF(t.payment_status='waiting-payment',t.total_payment,0)) AS SIGNED) AS amount_waiting,
  COALESCE(g.payment_status,t.payment_status) AS payment_status,
  CASE WHEN g.payment_status='waiting-payment' THEN 'pending'
       WHEN g.payment_status='mixed' THEN 'mixed' ELSE t.status END AS status,
  c.receipt_json AS checkout_snapshot
FROM `transaction` t
LEFT JOIN checkout_legacy_payments g ON g.transaction_id=t.id
LEFT JOIN customer_checkouts c ON c.transaction_id=t.id
WHERE NOT EXISTS (
  SELECT 1 FROM checkout_transaction_orders i
  WHERE i.source_payment_id=t.id AND i.transaction_id<>t.id
);
