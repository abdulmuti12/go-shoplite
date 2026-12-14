-- Adds 'paid-manual' so admins can flag manually-confirmed payments
-- distinctly from gateway-confirmed 'paid'.
ALTER TABLE `transaction`
  DROP CONSTRAINT `transaction_payment_status_enum`;

ALTER TABLE `transaction`
  ADD CONSTRAINT `transaction_payment_status_enum`
    CHECK (`payment_status` IN ('waiting-payment', 'paid', 'paid-manual', 'failed', 'refunded', 'cancel'));
