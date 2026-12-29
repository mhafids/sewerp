import { Show, type JSX } from 'solid-js';
import { Navigate } from '@solidjs/router';
import { useAuth } from '@/shared/hooks/useAuth';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';

export interface PermissionGuardProps {
  /** Single permission code required to render the children. */
  permission?: string;
  /** Any of these permission codes is enough (OR). */
  anyOf?: string[];
  fallback?: JSX.Element;
  children: JSX.Element;
}

function GuardLoading() {
  return (
    <div class="min-h-screen acrylic-canvas flex items-center justify-center p-6">
      <div class="w-full max-w-md space-y-3">
        <ShimmerSkeleton class="h-6 w-1/3" />
        <ShimmerSkeleton class="h-24 w-full" />
      </div>
    </div>
  );
}

function useGuard() {
  const auth = useAuth();

  const allowed = (permission?: string, anyOf?: string[]) => {
    if (permission) return auth.hasPermission(permission);
    if (anyOf?.length) return auth.hasAnyPermission(anyOf);
    return true;
  };

  return { auth, allowed };
}

/**
 * Renders children only when the current user holds the required permission.
 * Waits for the session bootstrap first, otherwise a page reload would flash a
 * 403 before the refresh-cookie exchange completes.
 */
export function PermissionGuard(props: PermissionGuardProps) {
  const { auth, allowed } = useGuard();

  return (
    <Show when={!auth.isLoading()} fallback={<GuardLoading />}>
      <Show
        when={auth.isAuthenticated() && allowed(props.permission, props.anyOf)}
        fallback={props.fallback ?? <Navigate href="/403" />}
      >
        {props.children}
      </Show>
    </Show>
  );
}

export interface CanProps {
  permission?: string;
  anyOf?: string[];
  fallback?: JSX.Element;
  children: JSX.Element;
}

/** Inline permission gate for action buttons. */
export function Can(props: CanProps) {
  const { auth, allowed } = useGuard();

  return (
    <Show when={!auth.isLoading() && allowed(props.permission, props.anyOf)} fallback={props.fallback ?? null}>
      {props.children}
    </Show>
  );
}
