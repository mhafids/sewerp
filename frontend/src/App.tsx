import { lazy, onMount, onCleanup, Suspense } from 'solid-js';
import { Router, Route } from '@solidjs/router';
import { QueryClientProvider } from '@tanstack/solid-query';
import { sharedQueryClient } from '@/shared/APIs';
import { SiteSettingsProvider } from '@/shared/contexts/SiteSettingsContext';
import { ToastContainer } from '@/shared/components/feedback/toast/ToastContainer';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { ProtectedRoute } from '@/shared/components/guards/ProtectedRoute';
import { RoleGuard } from '@/shared/components/guards/RoleGuard';
import { PermissionGuard } from '@/shared/components/guards/PermissionGuard';
import { Heading } from '@/shared/components/typography/Heading';
import { Text } from '@/shared/components/typography/Text';
import { Button } from '@/shared/components/ui/Button';
import { authService } from '@/modules/auth/services/auth.service';
import { clearSession } from '@/modules/auth/stores/session.store';

// Route-level code splitting: each page ships in its own chunk and is only
// fetched when the user navigates to it.
const OwnerDashboardPage = lazy(() =>
  import('@/modules/dashboard/pages/OwnerDashboardPage').then((m) => ({ default: m.OwnerDashboardPage }))
);

const LoginPage = lazy(() => import('@/modules/auth/pages/LoginPage').then((m) => ({ default: m.LoginPage })));
const AuthCallbackPage = lazy(() =>
  import('@/modules/auth/pages/AuthCallbackPage').then((m) => ({ default: m.AuthCallbackPage }))
);
const PendingApprovalPage = lazy(() =>
  import('@/modules/auth/pages/PendingApprovalPage').then((m) => ({ default: m.PendingApprovalPage }))
);
const ProfilePage = lazy(() => import('@/modules/auth/pages/ProfilePage').then((m) => ({ default: m.ProfilePage })));
const UsersAdminPage = lazy(() =>
  import('@/modules/auth/pages/UsersAdminPage').then((m) => ({ default: m.UsersAdminPage }))
);
const RoleManagementPage = lazy(() =>
  import('@/modules/auth/pages/RoleManagementPage').then((m) => ({ default: m.RoleManagementPage }))
);
const MenuManagementPage = lazy(() =>
  import('@/modules/auth/pages/MenuManagementPage').then((m) => ({ default: m.MenuManagementPage }))
);
const SettingsWebsitePage = lazy(() =>
  import('@/modules/auth/pages/SettingsWebsitePage').then((m) => ({ default: m.SettingsWebsitePage }))
);

const CustomerListPage = lazy(() =>
  import('@/modules/crm/pages/CustomerListPage').then((m) => ({ default: m.CustomerListPage }))
);
const CustomerFormPage = lazy(() =>
  import('@/modules/crm/pages/CustomerFormPage').then((m) => ({ default: m.CustomerFormPage }))
);
const CustomerDetailPage = lazy(() =>
  import('@/modules/crm/pages/CustomerDetailPage').then((m) => ({ default: m.CustomerDetailPage }))
);
const PriceListPage = lazy(() =>
  import('@/modules/crm/pages/PriceListPage').then((m) => ({ default: m.PriceListPage }))
);
const PriceListFormPage = lazy(() =>
  import('@/modules/crm/pages/PriceListFormPage').then((m) => ({ default: m.PriceListFormPage }))
);
const PriceListDetailPage = lazy(() =>
  import('@/modules/crm/pages/PriceListDetailPage').then((m) => ({ default: m.PriceListDetailPage }))
);
const SurchargeListPage = lazy(() =>
  import('@/modules/crm/pages/SurchargeListPage').then((m) => ({ default: m.SurchargeListPage }))
);
const SurchargeFormPage = lazy(() =>
  import('@/modules/crm/pages/SurchargeFormPage').then((m) => ({ default: m.SurchargeFormPage }))
);
const SurchargeDetailPage = lazy(() =>
  import('@/modules/crm/pages/SurchargeDetailPage').then((m) => ({ default: m.SurchargeDetailPage }))
);

const CourierListPage = lazy(() =>
  import('@/modules/fulfillment/pages/CourierListPage').then((m) => ({ default: m.CourierListPage }))
);
const CourierDetailPage = lazy(() =>
  import('@/modules/fulfillment/pages/CourierDetailPage').then((m) => ({ default: m.CourierDetailPage }))
);
const ShipmentListPage = lazy(() =>
  import('@/modules/fulfillment/pages/ShipmentListPage').then((m) => ({ default: m.ShipmentListPage }))
);
const CekOngkirPage = lazy(() =>
  import('@/modules/fulfillment/pages/CekOngkirPage').then((m) => ({ default: m.CekOngkirPage }))
);
const CekResiPage = lazy(() =>
  import('@/modules/fulfillment/pages/CekResiPage').then((m) => ({ default: m.CekResiPage }))
);
const PrintDeliveryNotePage = lazy(() =>
  import('@/modules/fulfillment/pages/PrintDeliveryNotePage').then((m) => ({ default: m.PrintDeliveryNotePage }))
);

const PaymentListPage = lazy(() =>
  import('@/modules/billing/pages/PaymentListPage').then((m) => ({ default: m.PaymentListPage }))
);
const PaymentDetailPage = lazy(() =>
  import('@/modules/billing/pages/PaymentDetailPage').then((m) => ({ default: m.PaymentDetailPage }))
);
const PaymentCreatePage = lazy(() =>
  import('@/modules/billing/pages/PaymentCreatePage').then((m) => ({ default: m.PaymentCreatePage }))
);
const OrderBillingDetailPage = lazy(() =>
  import('@/modules/billing/pages/OrderBillingDetailPage').then((m) => ({ default: m.OrderBillingDetailPage }))
);
const PaymentGatewayListPage = lazy(() =>
  import('@/modules/billing/pages/PaymentGatewayListPage').then((m) => ({ default: m.PaymentGatewayListPage }))
);
const PaymentGatewayDetailPage = lazy(() =>
  import('@/modules/billing/pages/PaymentGatewayDetailPage').then((m) => ({ default: m.PaymentGatewayDetailPage }))
);
const BelibayarPage = lazy(() =>
  import('@/modules/billing/pages/BelibayarPage').then((m) => ({ default: m.BelibayarPage }))
);
const PrintInvoicePage = lazy(() =>
  import('@/modules/billing/pages/PrintInvoicePage').then((m) => ({ default: m.PrintInvoicePage }))
);

const ReportingPage = lazy(() =>
  import('@/modules/reporting/pages/ReportingPage').then((m) => ({ default: m.ReportingPage }))
);

const OrderListPage = lazy(() =>
  import('@/modules/ordering/pages/OrderListPage').then((m) => ({ default: m.OrderListPage }))
);
const OrderFormPage = lazy(() =>
  import('@/modules/ordering/pages/OrderFormPage').then((m) => ({ default: m.OrderFormPage }))
);
const OrderDetailPage = lazy(() =>
  import('@/modules/ordering/pages/OrderDetailPage').then((m) => ({ default: m.OrderDetailPage }))
);
const OrderPaymentPage = lazy(() =>
  import('@/modules/ordering/pages/OrderPaymentPage').then((m) => ({ default: m.OrderPaymentPage }))
);
const PrintOrderNotaPage = lazy(() =>
  import('@/modules/ordering/pages/PrintOrderNotaPage').then((m) => ({ default: m.PrintOrderNotaPage }))
);
const PrintSpkPage = lazy(() =>
  import('@/modules/ordering/pages/PrintSpkPage').then((m) => ({ default: m.PrintSpkPage }))
);
const PrintCourierLabelPage = lazy(() =>
  import('@/modules/ordering/pages/PrintCourierLabelPage').then((m) => ({ default: m.PrintCourierLabelPage }))
);
const PrintOrderDeliveryNotePage = lazy(() =>
  import('@/modules/ordering/pages/PrintOrderDeliveryNotePage').then((m) => ({
    default: m.PrintOrderDeliveryNotePage,
  }))
);

const ComponentsShowcase = lazy(() =>
  import('@/shared/components/__showcase__/ComponentsShowcase').then((m) => ({
    default: m.ComponentsShowcase,
  }))
);

function PrintShowcasePage() {
  return (
    <PrintLayout title="Surat Perintah Kerja" paperSize="A4">
      <div class="border border-slate-300 p-4">
        <p class="font-mono font-bold">SPK #1ZTI8TUUYR</p>
        <p class="text-sm">Kaos Combed 30s — 60 Pcs</p>
      </div>
    </PrintLayout>
  );
}

function ForbiddenPage() {
  return (
    <div class="min-h-screen acrylic-canvas flex items-center justify-center p-4">
      <div class="acrylic-tint-sakura rounded-2xl p-6 max-w-sm w-full text-center space-y-3">
        <Heading level={1} tone="sakura">
          Akses Ditolak (403)
        </Heading>
        <Text variant="muted">Akun Anda tidak memiliki izin untuk halaman ini.</Text>
        <Button variant="primary" onClick={() => (window.location.href = '/')}>
          Kembali ke Beranda
        </Button>
      </div>
    </div>
  );
}

function RouteFallback() {
  return (
    <div class="min-h-screen acrylic-canvas flex items-center justify-center p-6">
      <div class="w-full max-w-md space-y-3">
        <ShimmerSkeleton class="h-6 w-1/3" />
        <ShimmerSkeleton class="h-24 w-full" />
        <ShimmerSkeleton class="h-24 w-full" />
      </div>
    </div>
  );
}

export function App() {
  onMount(() => {
    void authService.bootstrap();
    const onForcedLogout = () => {
      clearSession();
      window.location.assign('/login');
    };
    window.addEventListener('sewerp:logout', onForcedLogout);
    onCleanup(() => window.removeEventListener('sewerp:logout', onForcedLogout));
  });

  return (
    <QueryClientProvider client={sharedQueryClient}>
      <SiteSettingsProvider>
        <Suspense fallback={<RouteFallback />}>
          <Router>
            <Route path="/login" component={LoginPage} />
            <Route path="/auth/callback" component={AuthCallbackPage} />
            <Route path="/pending" component={PendingApprovalPage} />
            <Route path="/403" component={ForbiddenPage} />

            <Route path="/" component={OwnerDashboardPage} />
            <Route path="/profile" component={ProfilePage} />
            <Route
              path="/admin/users"
              component={() => (
                <PermissionGuard permission="menu.admin_users">
                  <UsersAdminPage />
                </PermissionGuard>
              )}
            />
            <Route
              path="/admin/roles"
              component={() => (
                <PermissionGuard permission="menu.admin_roles">
                  <RoleManagementPage />
                </PermissionGuard>
              )}
            />
            <Route
              path="/admin/menus"
              component={() => (
                <PermissionGuard permission="menu.admin_menus">
                  <MenuManagementPage />
                </PermissionGuard>
              )}
            />
            <Route
              path="/settings/website"
              component={() => (
                <PermissionGuard permission="menu.settings_website">
                  <SettingsWebsitePage />
                </PermissionGuard>
              )}
            />

            <Route path="/customers" component={CustomerListPage} />
            <Route path="/customers/new" component={CustomerFormPage} />
            <Route path="/customers/:id" component={CustomerDetailPage} />
            <Route path="/customers/:id/edit" component={CustomerFormPage} />
            <Route path="/price-lists" component={PriceListPage} />
            <Route path="/price-lists/new" component={PriceListFormPage} />
            <Route path="/price-lists/:id" component={PriceListDetailPage} />
            <Route path="/price-lists/:id/edit" component={PriceListFormPage} />
            <Route path="/surcharges" component={SurchargeListPage} />
            <Route path="/surcharges/new" component={SurchargeFormPage} />
            <Route path="/surcharges/:id" component={SurchargeDetailPage} />
            <Route path="/surcharges/:id/edit" component={SurchargeFormPage} />
            <Route path="/couriers" component={CourierListPage} />
            <Route path="/couriers/:id" component={CourierDetailPage} />
            <Route path="/shipments" component={ShipmentListPage} />
            <Route
              path="/cek-ongkir"
              component={() => (
                <PermissionGuard permission="menu.cek_ongkir">
                  <CekOngkirPage />
                </PermissionGuard>
              )}
            />
            <Route
              path="/cek-resi"
              component={() => (
                <PermissionGuard permission="menu.cek_resi">
                  <CekResiPage />
                </PermissionGuard>
              )}
            />
            <Route path="/shipments/:id/print/delivery-note" component={PrintDeliveryNotePage} />
            <Route path="/payments" component={PaymentListPage} />
            <Route path="/payments/pay" component={PaymentCreatePage} />
            <Route path="/payments/orders/:id" component={OrderBillingDetailPage} />
            <Route path="/payments/:id" component={PaymentDetailPage} />
            <Route path="/reporting" component={ReportingPage} />
            <Route path="/payment-gateways" component={PaymentGatewayListPage} />
            <Route path="/payment-gateways/belibayar" component={BelibayarPage} />
            <Route path="/payment-gateways/:id" component={PaymentGatewayDetailPage} />
            <Route path="/orders" component={OrderListPage} />
            <Route path="/orders/new" component={OrderFormPage} />
            <Route path="/orders/:id" component={OrderDetailPage} />
            <Route path="/orders/:id/edit" component={OrderFormPage} />
            <Route path="/orders/:id/payment" component={OrderPaymentPage} />
            <Route path="/orders/:id/print/nota" component={PrintOrderNotaPage} />
            <Route path="/orders/:id/print/spk" component={PrintSpkPage} />
            <Route path="/orders/:id/print/label" component={PrintCourierLabelPage} />
            <Route path="/orders/:id/print/delivery-note" component={PrintOrderDeliveryNotePage} />
            <Route path="/orders/:id/print/invoice" component={PrintInvoicePage} />
            <Route path="/_showcase/components" component={ComponentsShowcase} />
            <Route path="/_showcase/print" component={PrintShowcasePage} />
            <Route
              path="/_showcase/protected"
              component={() => (
                <ProtectedRoute isAuthenticated={() => false}>
                  <div>Secret</div>
                </ProtectedRoute>
              )}
            />
            <Route
              path="/_showcase/role-owner"
              component={() => (
                <RoleGuard allowedRoles={['owner']} userRoles={['production_staff']}>
                  <div>Khusus Pemilik</div>
                </RoleGuard>
              )}
            />
            <Route path="*" component={OwnerDashboardPage} />
          </Router>
        </Suspense>
      </SiteSettingsProvider>
      <ToastContainer />
    </QueryClientProvider>
  );
}
