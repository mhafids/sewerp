import { createSignal, splitProps, Show, untrack, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface TextareaProps extends JSX.TextareaHTMLAttributes<HTMLTextAreaElement> {
  label?: string | undefined;
  error?: string | undefined;
  maxLength?: number | undefined;
}

export function Textarea(props: TextareaProps) {
  const [local, rest] = splitProps(props, ['label', 'error', 'maxLength', 'class', 'onInput']);
  const [len, setLen] = createSignal(untrack(() => (typeof props.value === 'string' ? props.value.length : 0)));

  return (
    <div class={cn('space-y-1.5 min-w-0', local.class)}>
      <Show when={local.label}>
        <label class="block text-sm font-medium text-[#435246]">{local.label}</label>
      </Show>
      <textarea
        {...rest}
        maxLength={local.maxLength}
        aria-invalid={local.error ? 'true' : undefined}
        onInput={(e) => {
          setLen(e.currentTarget.value.length);
          if (typeof local.onInput === 'function') {
            local.onInput(e);
          }
        }}
        class={cn(
          'w-full min-h-[96px] p-3.5 rounded-xl border bg-white/90 text-base md:text-sm text-[#131B14] focus:outline-none focus:ring-2 focus:ring-matcha-500',
          local.error ? 'border-rose-500' : 'border-matcha-200'
        )}
      />
      <div class="flex items-center justify-between gap-2">
        <Show when={local.error} fallback={<span />}>
          <p class="text-xs font-medium text-rose-600">{local.error}</p>
        </Show>
        <Show when={local.maxLength !== undefined}>
          <span class="text-xs text-[#5F6F62] tabular-nums">
            {len()}/{local.maxLength}
          </span>
        </Show>
      </div>
    </div>
  );
}
