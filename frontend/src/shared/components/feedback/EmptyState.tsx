import { Show, type JSX } from 'solid-js';
import { Button } from '@/shared/components/ui/Button';
import { cn } from '@/shared/utils/cn';

export interface EmptyStateProps {
  icon?: JSX.Element | undefined;
  title: string;
  description?: string | undefined;
  actionLabel?: string | undefined;
  onAction?: (() => void) | undefined;
  secondaryAction?: JSX.Element | undefined;
  class?: string | undefined;
  classNames?:
    | {
        root?: string | undefined;
        iconBox?: string | undefined;
        title?: string | undefined;
        description?: string | undefined;
      }
    | undefined;
}

export function EmptyState(props: EmptyStateProps) {
  return (
    <div
      class={cn(
        'acrylic-card rounded-2xl p-8 text-center flex flex-col items-center justify-center gap-3 min-w-0',
        props.class,
        props.classNames?.root
      )}
    >
      <Show when={props.icon}>
        <div
          class={cn(
            'w-12 h-12 rounded-2xl bg-matcha-100 text-matcha-700 flex items-center justify-center mx-auto shrink-0',
            props.classNames?.iconBox
          )}
        >
          {props.icon}
        </div>
      </Show>
      <h3 class={cn('text-base font-semibold text-[#131B14]', props.classNames?.title)}>{props.title}</h3>
      <Show when={props.description}>
        <p class={cn('text-sm text-[#435246] max-w-sm', props.classNames?.description)}>{props.description}</p>
      </Show>
      <Show when={props.actionLabel && props.onAction}>
        <Button variant="primary" size="floor" onClick={props.onAction}>
          {props.actionLabel}
        </Button>
      </Show>
      {props.secondaryAction}
    </div>
  );
}
