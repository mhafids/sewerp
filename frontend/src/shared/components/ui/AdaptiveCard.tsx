import { splitProps, Show, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface AdaptiveCardProps extends JSX.HTMLAttributes<HTMLDivElement> {
  interactive?: boolean;
  header?: JSX.Element;
  footer?: JSX.Element;
  actions?: JSX.Element;
  classNames?: { root?: string; header?: string; body?: string; footer?: string };
}

export function AdaptiveCard(props: AdaptiveCardProps) {
  const [local, rest] = splitProps(props, [
    'interactive',
    'header',
    'footer',
    'actions',
    'class',
    'classNames',
    'children',
  ]);

  return (
    <div
      {...rest}
      class={cn(
        'acrylic-card rounded-2xl p-4 min-w-0',
        local.interactive && 'cursor-pointer active:scale-[0.99] transition-transform',
        local.class,
        local.classNames?.root
      )}
    >
      <Show when={local.header || local.actions}>
        <div class={cn('mb-3 flex items-start justify-between gap-2 min-w-0', local.classNames?.header)}>
          <div class="min-w-0 flex-1">{local.header}</div>
          <Show when={local.actions}>
            <div class="shrink-0 flex items-center gap-1.5">{local.actions}</div>
          </Show>
        </div>
      </Show>
      <div class={cn('min-w-0', local.classNames?.body)}>{local.children}</div>
      <Show when={local.footer}>
        <div class={cn('mt-3 pt-3 border-t border-matcha-100 min-w-0', local.classNames?.footer)}>{local.footer}</div>
      </Show>
    </div>
  );
}
