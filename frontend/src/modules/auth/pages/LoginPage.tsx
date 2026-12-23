import { createSignal, onMount, Show } from 'solid-js';
import { useNavigate, useSearchParams } from '@solidjs/router';
import { LoginForm } from '../components/LoginForm';
import { useAuth } from '@/shared/hooks/useAuth';
import { useSiteSettings } from '@/shared/contexts/SiteSettingsContext';

const ERROR_MESSAGES: Record<string, string> = {
  pending: 'Akun Anda masih menunggu persetujuan.',
  rejected: 'Pendaftaran akun Anda ditolak.',
  suspended: 'Akun Anda sedang ditangguhkan.',
  email_not_allowed: 'Akun Google ini tidak diizinkan untuk masuk.',
  invalid_state: 'Sesi masuk sudah habis. Silakan coba lagi.',
  invalid_callback: 'Gagal masuk. Silakan coba lagi.',
  login_failed: 'Gagal masuk. Silakan coba lagi.',
};

export function LoginPage() {
  const auth = useAuth();
  const site = useSiteSettings();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [ready, setReady] = createSignal(false);

  onMount(async () => {
    if (auth.isAuthenticated()) {
      void navigate('/', { replace: true });
      return;
    }
    await auth.bootstrap();
    setReady(true);
  });

  const errorKey = () => (params.error as string | undefined) ?? '';
  const errorMessage = () => ERROR_MESSAGES[errorKey()] ?? '';

  return (
    <div class="min-h-screen flex items-center justify-center p-4 bg-slate-50">
      <div class="w-full max-w-md bg-white rounded-2xl shadow-sm border border-slate-200/90 p-8 sm:p-10">
        <div class="text-center mb-8">
          <Show
            when={site.wideLogoUrl()}
            fallback={
              <div class="inline-flex items-center justify-center w-12 h-12 rounded-xl bg-indigo-600 text-white font-black text-xl shadow-md mb-3">
                {site.companyName().charAt(0).toUpperCase()}
              </div>
            }
          >
            {(url) => (
              <img
                src={url()}
                alt={site.companyName()}
                class="mx-auto mb-3 max-w-[220px] max-h-20 object-contain"
              />
            )}
          </Show>
          <h1 class="text-2xl font-bold text-slate-900 tracking-tight">{site.companyName()}</h1>
          <p class="text-sm text-slate-500 mt-1">Sistem Produksi Konveksi</p>
        </div>

        <Show when={errorMessage()}>
          <div class="mb-5 p-3 bg-rose-50 border border-rose-200 rounded-lg text-sm text-rose-700 font-medium">
            {errorMessage()}
          </div>
        </Show>

        <Show when={ready()} fallback={<div class="h-24 animate-pulse bg-slate-100 rounded-xl" />}>
          <LoginForm />
        </Show>

      </div>
    </div>
  );
}
