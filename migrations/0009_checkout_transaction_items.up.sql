-- Each order is one purchased item. A checkout has one active payment.
-- source_payment_id preserves the original per-item payment for historical carts.
CREATE TABLE IF NOT EXISTS checkout_transaction_orders (
  order_id BIGINT UNSIGNED PRIMARY KEY,
  transaction_id BIGINT UNSIGNED NOT NULL,
  source_payment_id BIGINT UNSIGNED NULL UNIQUE,
  INDEX ix_checkout_transaction (transaction_id)
) ENGINE=InnoDB;

INSERT INTO checkout_transaction_orders (order_id, transaction_id, source_payment_id)
SELECT o.id, c.transaction_id, p.id
FROM customer_checkouts c
JOIN (
  SELECT 0 AS n UNION ALL SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4
  UNION ALL SELECT 5 UNION ALL SELECT 6 UNION ALL SELECT 7 UNION ALL SELECT 8 UNION ALL SELECT 9
  UNION ALL SELECT 10 UNION ALL SELECT 11 UNION ALL SELECT 12 UNION ALL SELECT 13 UNION ALL SELECT 14
  UNION ALL SELECT 15 UNION ALL SELECT 16 UNION ALL SELECT 17 UNION ALL SELECT 18 UNION ALL SELECT 19
) line ON line.n < JSON_LENGTH(c.receipt_json, '$.items')
JOIN `order` o ON o.customer_id = c.customer_id
  AND o.order_code = JSON_UNQUOTE(JSON_EXTRACT(c.receipt_json, CONCAT('$.items[',line.n,'].order_code')))
JOIN `transaction` p ON p.order_id = o.id
WHERE JSON_LENGTH(c.receipt_json, '$.items') > 1
  AND p.transaction_code = CONCAT('TRX-', SUBSTRING(o.order_code, 5))
ON DUPLICATE KEY UPDATE order_id = VALUES(order_id);

CREATE OR REPLACE VIEW checkout_legacy_payments AS
SELECT i.transaction_id, SUM(t.total_payment) AS total_payment,
  SUM(CASE WHEN t.payment_status = 'waiting-payment' THEN t.total_payment ELSE 0 END) AS amount_waiting,
  CASE
    WHEN COUNT(DISTINCT t.payment_status) = 1 THEN MIN(t.payment_status)
    WHEN SUM(t.payment_status IN ('paid','paid-manual')) = COUNT(*) THEN 'paid-manual'
    WHEN SUM(t.payment_status IN ('paid','paid-manual','waiting-payment')) = COUNT(*) THEN 'waiting-payment'
    ELSE 'mixed'
  END AS payment_status
FROM checkout_transaction_orders i JOIN `transaction` t ON t.id = i.source_payment_id
GROUP BY i.transaction_id;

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
