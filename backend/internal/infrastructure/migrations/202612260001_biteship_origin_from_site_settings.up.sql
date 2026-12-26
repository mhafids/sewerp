-- Biteship origin now follows supporting.site_settings (Pengaturan Website).
-- Remove the obsolete manual origin form and its endpoint permission.
DELETE FROM iam.endpoint_permissions
WHERE method = 'PUT' AND path_pattern = '/api/v1/fulfillment/biteship/settings';

DROP TABLE IF EXISTS fulfillment.biteship_settings;
