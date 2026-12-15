ALTER TABLE `transaction`
  ADD COLUMN payment_due_at DATETIME(3) NULL,
  ADD COLUMN tracking_number VARCHAR(100) NOT NULL DEFAULT '',
  ADD COLUMN tracking_courier VARCHAR(100) NOT NULL DEFAULT '',
  ADD COLUMN shipped_at DATETIME(3) NULL,
  ADD COLUMN delivered_at DATETIME(3) NULL,
  ADD COLUMN refunded_at DATETIME(3) NULL,
  ADD INDEX ix_transaction_expiry (payment_status, payment_due_at, id);

CREATE OR REPLACE VIEW checkout_payments AS
SELECT t.id, t.transaction_code, t.order_id, t.address_id, t.note, t.shipping_cost, t.shipping_courier,
  t.shipping_service, t.shipping_service_name, t.shipping_etd, t.created_at, t.updated_at,
  CAST(COALESCE(g.total_payment,t.total_payment) AS SIGNED) AS total_payment,
  CAST(COALESCE(g.amount_waiting, IF(t.payment_status='waiting-payment',t.total_payment,0)) AS SIGNED) AS amount_waiting,
  COALESCE(g.payment_status,t.payment_status) AS payment_status,
  CASE WHEN g.payment_status='waiting-payment' THEN 'pending'
       WHEN g.payment_status='mixed' THEN 'mixed' ELSE t.status END AS status,
  c.receipt_json AS checkout_snapshot, c.transaction_id IS NOT NULL AS checkout_managed,
  t.payment_due_at, t.tracking_number, t.tracking_courier, t.shipped_at, t.delivered_at, t.refunded_at,
  (c.transaction_id IS NOT NULL AND COALESCE(g.payment_status,t.payment_status)='waiting-payment'
    AND NOT EXISTS (
      SELECT 1 FROM checkout_transaction_orders link
      JOIN `transaction` legacy_payment ON legacy_payment.id = link.source_payment_id
      WHERE link.transaction_id=t.id AND legacy_payment.payment_status<>'waiting-payment'
    )) AS can_cancel
FROM `transaction` t
LEFT JOIN checkout_legacy_payments g ON g.transaction_id=t.id
LEFT JOIN customer_checkouts c ON c.transaction_id=t.id
WHERE NOT EXISTS (
  SELECT 1 FROM checkout_transaction_orders i
  WHERE i.source_payment_id=t.id AND i.transaction_id<>t.id
);
