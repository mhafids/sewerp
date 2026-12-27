export const API_ENDPOINTS = {
  // IAM
  GOOGLE_START: '/api/v1/iam/auth/google/start',
  REFRESH: '/api/v1/iam/refresh',
  LOGOUT: '/api/v1/iam/logout',
  DEV_LOGIN: '/api/v1/iam/dev/login',
  ME: '/api/v1/iam/me',
  NAVIGATION: '/api/v1/iam/navigation',
  USERS: '/api/v1/iam/users',
  USER_APPROVE: (id: string) => `/api/v1/iam/users/${id}/approve`,
  USER_REJECT: (id: string) => `/api/v1/iam/users/${id}/reject`,
  USER_ROLES: (id: string) => `/api/v1/iam/users/${id}/roles`,
  USER_STATUS: (id: string) => `/api/v1/iam/users/${id}/status`,
  ROLES: '/api/v1/iam/roles',
  ROLE_DETAIL: (id: string) => `/api/v1/iam/roles/${id}`,
  ROLE_PERMISSIONS: (id: string) => `/api/v1/iam/roles/${id}/permissions`,
  PERMISSIONS: '/api/v1/iam/permissions',
  MENU_SECTIONS: '/api/v1/iam/menu-sections',
  MENU_SECTION_DETAIL: (id: string) => `/api/v1/iam/menu-sections/${id}`,
  MENUS: '/api/v1/iam/menus',
  MENU_DETAIL: (id: string) => `/api/v1/iam/menus/${id}`,
  MENU_ACTIONS: (id: string) => `/api/v1/iam/menus/${id}/actions`,
  MENU_ACTION_DETAIL: (id: string, actionId: string) =>
    `/api/v1/iam/menus/${id}/actions/${actionId}`,

  // CRM
  CUSTOMERS: '/api/v1/crm/customers',
  CUSTOMERS_SEARCH: '/api/v1/crm/customers/search',
  CUSTOMER_MERGE: '/api/v1/crm/customers/merge',
  PRICE_LISTS: '/api/v1/crm/price-lists',
  PRICE_LISTS_SEARCH: '/api/v1/crm/price-lists/search',
  PRICE_LISTS_AVAILABLE_CUSTOMERS: '/api/v1/crm/price-lists/available-customers',
  SURCHARGES: '/api/v1/crm/surcharges',
  SURCHARGES_SEARCH: '/api/v1/crm/surcharges/search',

  // Ordering
  ORDERS: '/api/v1/ordering/orders',
  ORDERS_AVAILABLE_CUSTOMERS: '/api/v1/ordering/orders/available-customers',
  ORDER_DETAIL: (id: string) => `/api/v1/ordering/orders/${id}`,
  ORDER_ARCHIVE: (id: string) => `/api/v1/ordering/orders/${id}/archive`,
  ORDER_PROCESS: (id: string) => `/api/v1/ordering/orders/${id}/process`,
  ORDER_QC: (id: string) => `/api/v1/ordering/orders/${id}/qc`,
  ORDER_SHIP: (id: string) => `/api/v1/ordering/orders/${id}/ship`,
  ORDER_COMPLETE: (id: string) => `/api/v1/ordering/orders/${id}/complete`,
  ORDER_PAY: (id: string) => `/api/v1/ordering/orders/${id}/pay`,
  ORDER_PAUSE: (id: string) => `/api/v1/ordering/orders/${id}/pause`,
  ORDER_RESUME: (id: string) => `/api/v1/ordering/orders/${id}/resume`,
  ORDERS_CALENDAR: '/api/v1/ordering/orders/calendar',
  CALENDAR_HOLIDAYS: '/api/v1/calendar/holidays',
  CALENDAR_HOLIDAYS_SYNC: '/api/v1/calendar/holidays/sync',
  CALENDAR_WEEKEND_DAYS: '/api/v1/calendar/weekend-days',
  ORDER_CONFIRM: (id: string) => `/api/v1/ordering/orders/${id}/confirm`,
  ORDER_CANCEL: (id: string) => `/api/v1/ordering/orders/${id}/cancel`,
  ORDER_GATE_OVERRIDE: (id: string) => `/api/v1/ordering/orders/${id}/override-gate`,
  ORDER_PRINT_SPK: (id: string) => `/api/v1/ordering/orders/${id}/print/spk`,
  ORDER_DESIGNS: (orderId: string, itemId: string) => `/api/v1/ordering/orders/${orderId}/items/${itemId}/designs`,
  DESIGN_REVIEW: (id: string) => `/api/v1/ordering/designs/${id}/review`,

  // Production
  PRODUCTION_JOBS: '/api/v1/production/jobs',
  MY_QUEUE: '/api/v1/production/my-queue',
  PRODUCTION_ASSIGN: (id: string) => `/api/v1/production/jobs/${id}/assign`,
  PRODUCTION_ADVANCE: (id: string) => `/api/v1/production/jobs/${id}/advance`,
  PRODUCTION_ISSUE: (id: string) => `/api/v1/production/jobs/${id}/issue`,
  PRODUCTION_RESOLVE_ISSUE: (id: string) => `/api/v1/production/jobs/${id}/resolve-issue`,

  // QC
  QC_QUEUE: '/api/v1/qc/queue',
  QC_CHECKS: '/api/v1/qc/checks',

  // Billing
  PAYMENTS: '/api/v1/billing/payments',
  PAYMENT_DETAIL: (id: string) => `/api/v1/billing/payments/${id}`,
  PAYMENT_VERIFY: (id: string) => `/api/v1/billing/payments/${id}/verify`,
  PAYMENT_VOID: (id: string) => `/api/v1/billing/payments/${id}/void`,
  PAYMENT_GATEWAYS: '/api/v1/billing/payment-gateways',
  PAYMENT_GATEWAY_DETAIL: (id: string) => `/api/v1/billing/payment-gateways/${id}`,
  PAYMENT_GATEWAY_STATUS: (id: string) => `/api/v1/billing/payment-gateways/${id}/status`,
  PAYMENT_GATEWAY_FEE: (id: string) => `/api/v1/billing/payment-gateways/${id}/fee`,
  PAYMENT_GATEWAY_ACCOUNTS: (id: string) => `/api/v1/billing/payment-gateways/${id}/accounts`,
  PAYMENT_GATEWAY_ACCOUNT: (id: string, accountId: string) => `/api/v1/billing/payment-gateways/${id}/accounts/${accountId}`,
  MANUAL_TRANSFER_ACCOUNTS: '/api/v1/billing/payment-gateways/manual-transfer-accounts',

  // Belibayar Direct API
  BELIBAYAR_STATUS: '/api/v1/billing/belibayar/status',
  BELIBAYAR_BALANCE: '/api/v1/billing/belibayar/balance',
  BELIBAYAR_CHANNELS: '/api/v1/billing/belibayar/channels',
  BELIBAYAR_SYNC_GATEWAYS: '/api/v1/billing/belibayar/gateways/sync',
  BELIBAYAR_PAYMENTS: '/api/v1/billing/belibayar/payments',
  BELIBAYAR_PAYMENT_STATUS: (id: string) => `/api/v1/billing/belibayar/payments/${id}/status`,
  BELIBAYAR_PAYMENT_CANCEL: (id: string) => `/api/v1/billing/belibayar/payments/${id}/cancel`,
  BELIBAYAR_PAYMENT_SIMULATE: (id: string) => `/api/v1/billing/belibayar/payments/${id}/simulate`,
  BELIBAYAR_PENDING_PAYMENT: (orderId: string) =>
    `/api/v1/billing/belibayar/orders/${orderId}/pending`,
  BELIBAYAR_PAYMENT_LINKS: '/api/v1/billing/belibayar/payment-links/',
  BELIBAYAR_PAYMENT_LINK_STATUS: (id: string) =>
    `/api/v1/billing/belibayar/payment-links/${id}/status`,
  BELIBAYAR_PAYMENT_LINK_CANCEL: (id: string) =>
    `/api/v1/billing/belibayar/payment-links/${id}/cancel`,
  BELIBAYAR_STATIC_QRIS: '/api/v1/billing/belibayar/qris-static/',
  BELIBAYAR_STATIC_QRIS_DETAIL: (id: string) => `/api/v1/billing/belibayar/qris-static/${id}`,
  BELIBAYAR_STATIC_QRIS_DEACTIVATE: (id: string) =>
    `/api/v1/billing/belibayar/qris-static/${id}/deactivate`,
  BELIBAYAR_STATIC_QRIS_SIMULATE: (id: string) =>
    `/api/v1/billing/belibayar/qris-static/${id}/simulate`,
  BELIBAYAR_WITHDRAW_BANKS: '/api/v1/billing/belibayar/withdraw/banks',
  BELIBAYAR_WITHDRAW_INQUIRY: '/api/v1/billing/belibayar/withdraw/inquiry',
  BELIBAYAR_WITHDRAW: '/api/v1/billing/belibayar/withdraw',
  BELIBAYAR_WITHDRAW_STATUS: (reference: string) =>
    `/api/v1/billing/belibayar/withdraw/${reference}/status`,
  BELIBAYAR_TRANSACTIONS: '/api/v1/billing/belibayar/transactions',
  REFUNDS: '/api/v1/billing/refunds',
  PRINT_INVOICE: (orderId: string) => `/api/v1/billing/orders/${orderId}/print/invoice`,

  // Fulfillment
  SHIPMENTS: '/api/v1/fulfillment/shipments',
  SHIPMENT_DETAIL: (id: string) => `/api/v1/fulfillment/shipments/${id}`,
  SHIPMENT_STATUS: (id: string) => `/api/v1/fulfillment/shipments/${id}/status`,
  SHIPMENT_RECEIPT: (id: string) => `/api/v1/fulfillment/shipments/${id}/receipt`,
  SHIPMENT_PACKAGE_STATUS: (shipmentId: string, packageId: string) =>
    `/api/v1/fulfillment/shipments/${shipmentId}/packages/${packageId}/status`,
  PRINT_DELIVERY_NOTE: (id: string) => `/api/v1/fulfillment/shipments/${id}/print/delivery-note`,

  // Fulfillment — Couriers
  COURIERS: '/api/v1/fulfillment/couriers',
  COURIERS_SEARCH: '/api/v1/fulfillment/couriers/search',
  COURIERS_ONGOING_COUNTS: '/api/v1/fulfillment/couriers/ongoing-counts',
  COURIER_STATUS: (id: string) => `/api/v1/fulfillment/couriers/${id}/status`,
  COURIER_SERVICES: (id: string) => `/api/v1/fulfillment/couriers/${id}/services`,
  COURIER_SERVICE_DETAIL: (id: string, serviceId: string) =>
    `/api/v1/fulfillment/couriers/${id}/services/${serviceId}`,
  COURIER_SERVICE_STATUS: (id: string, serviceId: string) =>
    `/api/v1/fulfillment/couriers/${id}/services/${serviceId}/status`,
  COURIER_SHIPMENTS: (id: string) => `/api/v1/fulfillment/couriers/${id}/shipments`,
  COURIER_SERVICE_BITESHIP_STATUS: (id: string, serviceId: string) =>
    `/api/v1/fulfillment/couriers/${id}/services/${serviceId}/biteship-status`,
  SHIPMENT_TRACKING: (id: string) => `/api/v1/fulfillment/shipments/${id}/tracking`,

  // Fulfillment — Biteship
  BITESHIP_STATUS: '/api/v1/fulfillment/biteship/status',
  BITESHIP_SETTINGS: '/api/v1/fulfillment/biteship/settings',
  BITESHIP_AREAS: '/api/v1/fulfillment/biteship/areas',
  BITESHIP_RATES: '/api/v1/fulfillment/biteship/rates',
  BITESHIP_ORDERS: '/api/v1/fulfillment/biteship/orders',
  BITESHIP_ORDER_CANCEL: (id: string) => `/api/v1/fulfillment/biteship/orders/${id}/cancel`,
  BITESHIP_SYNC_COURIERS: '/api/v1/fulfillment/biteship/sync-couriers',

  // Fulfillment — KALOG
  KALOG_OPTIONS: '/api/v1/fulfillment/kalog/options',
  KALOG_RATES: '/api/v1/fulfillment/kalog/rates',

  // Fulfillment — Shipping tools (merged Cek Ongkir & standalone Cek Resi)
  SHIPPING_RATES: '/api/v1/fulfillment/shipping/rates',
  SHIPPING_TRACKING: '/api/v1/fulfillment/shipping/tracking',

  // Supporting
  UPLOADS: '/api/v1/supporting/uploads',
  ASSETS: '/api/v1/supporting/assets',
  ASSET_UPLOAD_KEYS: '/api/v1/supporting/assets/upload-keys',
  ASSET_ACCESS_LINKS: (id: string) => `/api/v1/supporting/assets/${id}/access-links`,
  ASSET_VIEW: (id: string) => `/api/v1/supporting/assets/${id}/view`,
  ASSET_DOWNLOAD: (id: string) => `/api/v1/supporting/assets/${id}/download`,
  NOTIFICATIONS: '/api/v1/supporting/notifications',
  NOTIFICATIONS_READ_ALL: '/api/v1/supporting/notifications/read-all',
  NOTIFICATION_READ: (id: string) => `/api/v1/supporting/notifications/${id}/read`,
  AUDIT_LOGS: '/api/v1/supporting/audit-logs',
  SITE_SETTINGS_PUBLIC: '/api/v1/supporting/site-settings/public',
  SITE_SETTINGS: '/api/v1/supporting/site-settings/',
  SITE_SETTINGS_LOGO: (variant: string) =>
    `/api/v1/supporting/site-settings/logo/${variant}`,

  // Reporting & Dashboard
  REPORTING_DASHBOARD: '/api/v1/reporting/dashboard',
  REPORTING_PREVIEW: '/api/v1/reporting/preview',
  REPORTING_EXPORT: '/api/v1/reporting/export',
};
