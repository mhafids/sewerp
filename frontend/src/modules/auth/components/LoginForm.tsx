import { createSignal, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { LogIn, ShieldCheck } from 'lucide-solid';
import { useAuth } from '@/shared/hooks/useAuth';
import { useToast } from '@/shared/hooks/useToast';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { problemMessage } from '@/shared/APIs/types';

export function LoginForm() {
  const auth = useAuth();
  const toast = useToast();
  const navigate = useNavigate();
  const [email, setEmail] = createSignal('');
  const [loading, setLoading] = createSignal(false);

  // Dev login only exists for local development. The backend refuses it in
  // production regardless of what the client shows.
  const devEnabled = import.meta.env.DEV;

  const handleDevLogin = async (e: Event) => {
    e.preventDefault();
    if (!email()) return;
    setLoading(true);
    try {
      const user = await auth.devLogin(email());
      if (user.status === 'active') {
        toast.success('Masuk pengembangan berhasil', `Selamat datang, ${user.full_name}.`);
        void navigate('/');
      } else {
        void navigate('/pending');
      }
    } catch (err) {
      toast.error('Gagal', problemMessage(err, 'Masuk pengembangan gagal.'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div class="space-y-5">
      <Button
        size="floor"
        class="w-full"
        leftIcon={
          <svg viewBox="0 0 24 24" class="w-5 h-5" aria-hidden="true">
            <path
              fill="#4285F4"
              d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 0 1-2.2 3.32v2.76h3.57c2.08-1.92 3.27-4.74 3.27-8.09Z"
            />
            <path
              fill="#34A853"
              d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.76c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84A11 11 0 0 0 12 23Z"
            />
            <path fill="#FBBC05" d="M5.84 14.11a6.6 6.6 0 0 1 0-4.22V7.05H2.18a11 11 0 0 0 0 9.9l3.66-2.84Z" />
            <path
              fill="#EA4335"
              d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15A11 11 0 0 0 2.18 7.05l3.66 2.84C6.71 7.3 9.14 5.38 12 5.38Z"
            />
          </svg>
        }
        onClick={() => auth.startGoogle('/')}
      >
        Masuk dengan Google
      </Button>

      <p class="text-center text-xs text-slate-500 flex items-center justify-center gap-1.5">
        <ShieldCheck class="w-3.5 h-3.5" />
        Masuk dengan akun Google yang sudah disetujui.
      </p>

      <Show when={devEnabled}>
        <div class="pt-5 border-t border-slate-100 space-y-3">
          <p class="text-[11px] font-semibold uppercase tracking-wider text-slate-400">Masuk Pengembangan</p>
          <form onSubmit={handleDevLogin} class="space-y-2">
            <Input
              label="Email"
              type="email"
              placeholder="dev@sewerp.local"
              value={email()}
              onInput={(e) => setEmail(e.currentTarget.value)}
            />
            <Button
              type="submit"
              variant="outline"
              class="w-full"
              size="sm"
              loading={loading()}
              leftIcon={<LogIn class="w-4 h-4" />}
            >
              Masuk tanpa Google (khusus pengembang)
            </Button>
          </form>
        </div>
      </Show>
    </div>
  );
}
