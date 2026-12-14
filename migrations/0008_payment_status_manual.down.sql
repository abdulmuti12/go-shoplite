ALTER TABLE `transaction`
  DROP CONSTRAINT `transaction_payment_status_enum`;

ALTER TABLE `transaction`
  ADD CONSTRAINT `transaction_payment_status_enum`
    CHECK (`payment_status` IN ('waiting-payment', 'paid', 'failed', 'refunded', 'cancel'));
