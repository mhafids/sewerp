import { Show, type JSX } from 'solid-js';
import { Navigate } from '@solidjs/router';

export interface ProtectedRouteProps {
  isAuthenticated: () => boolean;
  redirectTo?: string;
  children: JSX.Element;
}

export function ProtectedRoute(props: ProtectedRouteProps) {
  return (
    <Show when={props.isAuthenticated()} fallback={<Navigate href={props.redirectTo ?? '/login'} />}>
      {props.children}
    </Show>
  );
}
