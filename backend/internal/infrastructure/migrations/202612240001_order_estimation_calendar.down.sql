DROP TABLE IF EXISTS supporting.holiday_sync_logs;
DROP TABLE IF EXISTS supporting.holidays;
DROP TABLE IF EXISTS supporting.weekend_days;

DELETE FROM iam.endpoint_permissions WHERE path_pattern IN (
    '/api/v1/ordering/orders/calendar',
    '/api/v1/ordering/orders/:id/pause',
    '/api/v1/ordering/orders/:id/resume',
    '/api/v1/calendar/holidays',
    '/api/v1/calendar/holidays/sync',
    '/api/v1/calendar/weekend-days'
);

DELETE FROM iam.role_permissions WHERE permission_id IN (
    SELECT id FROM iam.permissions WHERE code IN ('api.calendar.read', 'api.calendar.write')
);
DELETE FROM iam.permissions WHERE code IN ('api.calendar.read', 'api.calendar.write');

DROP TABLE IF EXISTS ordering.order_pauses;
DROP TABLE IF EXISTS ordering.order_timelines;
DROP TABLE IF EXISTS ordering.order_item_estimates;

ALTER TABLE crm.price_list_items DROP COLUMN IF EXISTS duration_days;
ALTER TABLE crm.surcharges DROP COLUMN IF EXISTS duration_days;
