DELETE FROM iam.endpoint_permissions WHERE path_pattern LIKE '/api/v1/billing/payment-gateways/%accounts%';
DROP TABLE IF EXISTS billing.payment_gateway_accounts;
