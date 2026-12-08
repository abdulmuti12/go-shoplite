ALTER TABLE `transaction`
  DROP CONSTRAINT `transaction_payment_status_enum`,
  DROP COLUMN `payment_status`;
