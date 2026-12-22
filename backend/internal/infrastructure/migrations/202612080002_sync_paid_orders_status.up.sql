-- Sync status and payment_status for orders that already have paid_amount > 0
UPDATE ordering.orders
SET
    status = 'process',
    payment_status = CASE
        WHEN paid_amount >= GREATEST(grand_total, total_amount) AND GREATEST(grand_total, total_amount) > 0 THEN 'paid'
        WHEN paid_amount > 0 THEN 'partial'
        ELSE 'unpaid'
    END,
    updated_at = NOW()
WHERE deleted_at IS NULL
  AND status IN ('confirmed', 'waiting-payment')
  AND paid_amount > 0;

UPDATE ordering.orders
SET
    payment_status = CASE
        WHEN paid_amount >= GREATEST(grand_total, total_amount) AND GREATEST(grand_total, total_amount) > 0 THEN 'paid'
        WHEN paid_amount > 0 THEN 'partial'
        ELSE 'unpaid'
    END,
    updated_at = NOW()
WHERE deleted_at IS NULL
  AND paid_amount > 0
  AND payment_status = 'unpaid';
