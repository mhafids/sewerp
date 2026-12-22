-- Remove every Sumopod artifact persisted in the database. Historical payment
-- rows are deleted on purpose; affected orders have their paid summary
-- recomputed from the remaining verified payments.

CREATE TEMP TABLE sumopod_affected_orders AS
SELECT DISTINCT order_id
FROM billing.payments
WHERE LOWER(COALESCE(gateway_name, '')) = 'sumopod';

DELETE FROM supporting.audit_logs
WHERE domain = 'billing_sumopod_qris';

DELETE FROM billing.payment_voids
WHERE payment_id IN (
    SELECT id FROM billing.payments
    WHERE LOWER(COALESCE(gateway_name, '')) = 'sumopod'
);

DELETE FROM billing.payments
WHERE LOWER(COALESCE(gateway_name, '')) = 'sumopod';

DELETE FROM billing.payment_gateways
WHERE LOWER(provider) = 'sumopod';

-- Recompute affected orders from remaining verified, non-voided payments.
WITH sums AS (
    SELECT a.order_id,
           COALESCE(SUM(p.amount) FILTER (
               WHERE p.is_voided = false AND p.status = 'verified'
           ), 0) AS verified_sum
    FROM sumopod_affected_orders a
    LEFT JOIN billing.payments p ON p.order_id = a.order_id
    GROUP BY a.order_id
)
UPDATE ordering.orders o
SET paid_amount = s.verified_sum,
    payment_status = CASE
        WHEN o.payment_status = 'refunded' THEN 'refunded'
        WHEN s.verified_sum >= o.total_amount AND o.total_amount > 0 THEN 'paid'
        WHEN s.verified_sum > 0 THEN 'partial'
        ELSE 'unpaid'
    END,
    updated_at = NOW()
FROM sums s
WHERE o.id = s.order_id;

DELETE FROM iam.endpoint_permissions
WHERE path_pattern IN (
    '/api/v1/billing/qris/webhook',
    '/api/v1/billing/qris/payments',
    '/api/v1/billing/qris/payments/:paymentId/status'
);

DROP TABLE IF EXISTS sumopod_affected_orders;
