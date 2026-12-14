CREATE OR REPLACE VIEW checkout_payments AS
SELECT t.id, t.transaction_code, t.order_id, t.address_id, t.note, t.created_at, t.updated_at,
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

ALTER TABLE `transaction`
  DROP COLUMN `shipping_etd`,
  DROP COLUMN `shipping_service_name`,
  DROP COLUMN `shipping_service`,
  DROP COLUMN `shipping_courier`,
  DROP COLUMN `shipping_cost`;
