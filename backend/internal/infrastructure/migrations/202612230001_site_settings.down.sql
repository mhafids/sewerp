DELETE FROM iam.endpoint_permissions
WHERE method = 'GET' AND path_pattern = '/api/v1/supporting/site-settings/public';
DELETE FROM iam.endpoint_permissions
WHERE method = 'GET' AND path_pattern = '/api/v1/supporting/site-settings/logo/:variant';
DELETE FROM iam.endpoint_permissions
WHERE path_pattern IN (
    '/api/v1/supporting/site-settings/',
    '/api/v1/supporting/site-settings/logo/:variant'
);

DELETE FROM iam.menus WHERE key = 'settings-website';

DELETE FROM iam.permissions
WHERE code IN (
    'menu.settings_website',
    'api.supporting.settings.read',
    'api.supporting.settings.write'
);

DROP TABLE IF EXISTS supporting.site_logos;
DROP TABLE IF EXISTS supporting.site_bank_accounts;
DROP TABLE IF EXISTS supporting.site_settings;
