import { Show, type JSX } from 'solid-js';
import { Navigate } from '@solidjs/router';

export interface RoleGuardProps {
  allowedRoles: string[];
  userRoles: string[];
  fallback?: JSX.Element;
  children: JSX.Element;
}

export function RoleGuard(props: RoleGuardProps) {
  const allowed = () => props.userRoles.some((r) => props.allowedRoles.includes(r));

  return (
    <Show when={allowed()} fallback={props.fallback ?? <Navigate href="/403" />}>
      {props.children}
    </Show>
  );
}
