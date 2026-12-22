import { createSignal, onMount, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { Clock, LogOut, RefreshCw } from 'lucide-solid';
import { useAuth } from '@/shared/hooks/useAuth';
import { Button } from '@/shared/components/ui/Button';
import { Heading } from '@/shared/components/typography/Heading';
import { Text } from '@/shared/components/typography/Text';

export function PendingApprovalPage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const [checking, setChecking] = createSignal(false);
  const [message, setMessage] = createSignal('');

  onMount(async () => {
    if (!auth.isAuthenticated()) {
      await auth.bootstrap();
    }
  });

  const checkStatus = async () => {
    setChecking(true);
    setMessage('');
    const user = await auth.refresh();
    setChecking(false);
    if (!user) {
      void navigate('/login', { replace: true });
      return;
    }
    if (user.status === 'active') {
      void navigate('/', { replace: true });
      return;
    }
    if (user.status === 'rejected' || user.status === 'suspended') {
      void navigate('/403', { replace: true });
      return;
    }
    setMessage('Status masih menunggu persetujuan owner.');
  };

  const logout = async () => {
    await auth.logout();
    void navigate('/login', { replace: true });
  };

  return (
    <div class="min-h-screen acrylic-canvas flex items-center justify-center p-4">
      <div class="acrylic-overlay rounded-2xl p-8 max-w-md w-full space-y-5 text-center">
        <div class="w-14 h-14 mx-auto rounded-2xl bg-amber-100 text-amber-700 flex items-center justify-center">
          <Clock class="w-7 h-7" />
        </div>
        <Heading level={1}>Menunggu Persetujuan</Heading>
        <Text variant="muted">
          Akun Google Anda sudah terdaftar{''}
          <Show when={auth.user()?.email}>
            {' '}sebagai <span class="font-semibold">{auth.user()?.email}</span>{' '}
          </Show>
          dan sedang menunggu owner memberikan role akses. Anda bisa menutup halaman ini dan kembali nanti.
        </Text>
        <Show when={message()}>
          <p class="text-xs text-amber-700 bg-amber-50 border border-amber-200 rounded-lg p-2.5">{message()}</p>
        </Show>
        <div class="flex flex-col gap-2">
          <Button onClick={checkStatus} loading={checking()} leftIcon={<RefreshCw class="w-4 h-4" />}>
            Cek Status Persetujuan
          </Button>
          <Button variant="ghost" onClick={logout} leftIcon={<LogOut class="w-4 h-4" />}>
            Keluar
          </Button>
        </div>
      </div>
    </div>
  );
}
