import { splitProps, For, Show, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface SelectOption {
  value: string;
  label: string;
  disabled?: boolean;
}

export interface SelectProps extends JSX.SelectHTMLAttributes<HTMLSelectElement> {
  label?: string | undefined;
  options: SelectOption[];
  placeholder?: string | undefined;
  error?: string | undefined;
  classNames?:
    | { root?: string | undefined; select?: string | undefined; label?: string | undefined; error?: string | undefined }
    | undefined;
}

export function Select(props: SelectProps) {
  const [local, rest] = splitProps(props, ['label', 'options', 'placeholder', 'error', 'class', 'classNames']);

  return (
    <div class={cn('space-y-1.5 min-w-0', local.class, local.classNames?.root)}>
      <Show when={local.label}>
        <label class={cn('block text-sm font-medium text-[#435246]', local.classNames?.label)}>{local.label}</label>
      </Show>
      <select
        {...rest}
        aria-invalid={local.error ? 'true' : undefined}
        class={cn(
          'w-full h-12 md:h-10 px-4 md:px-3.5 rounded-xl md:rounded-lg border bg-white/90 text-base md:text-sm text-[#131B14] focus:outline-none focus:ring-2 focus:ring-matcha-500',
          local.error ? 'border-rose-500' : 'border-matcha-200',
          local.classNames?.select
        )}
      >
        <Show when={local.placeholder}>
          <option value="">{local.placeholder}</option>
        </Show>
        <For each={local.options}>
          {(opt) => (
            <option value={opt.value} disabled={opt.disabled}>
              {opt.label}
            </option>
          )}
        </For>
      </select>
      <Show when={local.error}>
        <p class={cn('text-xs font-medium text-rose-600', local.classNames?.error)}>{local.error}</p>
      </Show>
    </div>
  );
}
