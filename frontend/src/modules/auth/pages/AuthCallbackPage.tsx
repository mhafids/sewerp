import { onMount } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { useAuth } from '@/shared/hooks/useAuth';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';

/**
 * Landing page after the Google callback. The backend already set the HttpOnly
 * refresh cookie, so this page only exchanges it for an access token.
 */
export function AuthCallbackPage() {
  const auth = useAuth();
  const navigate = useNavigate();

  onMount(async () => {
    const user = await auth.bootstrap();
    if (!user) {
      void navigate('/login?error=login_failed', { replace: true });
      return;
    }
    switch (user.status) {
      case 'pending':
        void navigate('/pending', { replace: true });
        break;
      case 'active':
        void navigate('/', { replace: true });
        break;
      default:
        void navigate('/403', { replace: true });
    }
  });

  return (
    <div class="min-h-screen acrylic-canvas flex items-center justify-center p-6">
      <div class="w-full max-w-md space-y-3 text-center">
        <ShimmerSkeleton class="h-6 w-1/3 mx-auto" />
        <ShimmerSkeleton class="h-24 w-full" />
        <p class="text-sm text-slate-500">Menyelesaikan proses login…</p>
      </div>
    </div>
  );
}
