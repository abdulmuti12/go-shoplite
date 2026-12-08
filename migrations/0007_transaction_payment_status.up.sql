ALTER TABLE `transaction`
  ADD COLUMN `payment_status` VARCHAR(15) NOT NULL DEFAULT 'waiting-payment' AFTER `status`,
  ADD CONSTRAINT `transaction_payment_status_enum`
    CHECK (`payment_status` IN ('waiting-payment', 'paid', 'failed', 'refunded', 'cancel'));
