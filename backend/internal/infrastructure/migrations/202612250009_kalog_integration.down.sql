DELETE FROM iam.endpoint_permissions
WHERE path_pattern IN (
    '/api/v1/fulfillment/kalog/options',
    '/api/v1/fulfillment/kalog/rates'
);
