import { createSignal, splitProps, Show, type JSX } from 'solid-js';
import { Eye, EyeOff } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface TextInputProps extends Omit<JSX.InputHTMLAttributes<HTMLInputElement>, 'prefix'> {
  label?: string | undefined;
  error?: string | undefined;
  hint?: string | undefined;
  prefix?: JSX.Element | undefined;
  suffix?: JSX.Element | undefined;
  classNames?:
    | { root?: string | undefined; input?: string | undefined; label?: string | undefined; error?: string | undefined }
    | undefined;
}

export function TextInput(props: TextInputProps) {
  const [local, rest] = splitProps(props, [
    'label',
    'error',
    'hint',
    'prefix',
    'suffix',
    'type',
    'class',
    'classNames',
  ]);
  const [showPwd, setShowPwd] = createSignal(false);
  const inputType = () => (local.type === 'password' && showPwd() ? 'text' : (local.type ?? 'text'));

  return (
    <div class={cn('space-y-1.5 min-w-0', local.class, local.classNames?.root)}>
      <Show when={local.label}>
        <label class={cn('block text-sm font-medium text-[#435246]', local.classNames?.label)}>{local.label}</label>
      </Show>
      <div
        class={cn(
          'flex items-center h-12 md:h-10 px-3.5 rounded-xl md:rounded-lg border bg-white/90 focus-within:ring-2 focus-within:ring-matcha-500',
          local.error ? 'border-rose-500' : 'border-matcha-200'
        )}
      >
        <Show when={local.prefix}>
          <span class="mr-2 shrink-0 text-[#5F6F62] inline-flex items-center justify-center">{local.prefix}</span>
        </Show>
        <input
          {...rest}
          type={inputType()}
          aria-invalid={local.error ? 'true' : undefined}
          class={cn(
            'w-full min-w-0 bg-transparent text-base md:text-sm text-[#131B14] focus:outline-none',
            local.classNames?.input
          )}
        />
        <Show when={local.type === 'password'}>
          <button
            type="button"
            onClick={() => setShowPwd((v) => !v)}
            aria-label="Tampilkan sandi"
            class="ml-2 p-1 text-[#5F6F62] shrink-0 inline-flex items-center justify-center"
          >
            <Show when={showPwd()} fallback={<Eye class="w-4 h-4" />}>
              <EyeOff class="w-4 h-4" />
            </Show>
          </button>
        </Show>
        <Show when={local.suffix}>
          <span class="ml-2 shrink-0 inline-flex items-center justify-center">{local.suffix}</span>
        </Show>
      </div>
      <Show when={local.error}>
        <p class={cn('text-xs font-medium text-rose-600', local.classNames?.error)}>{local.error}</p>
      </Show>
      <Show when={!local.error && local.hint}>
        <p class="text-xs text-[#5F6F62]">{local.hint}</p>
      </Show>
    </div>
  );
}
