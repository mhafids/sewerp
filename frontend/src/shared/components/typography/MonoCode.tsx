import { mergeProps, splitProps, Show, type JSX } from 'solid-js';
import { Copy } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface MonoCodeProps extends Omit<JSX.HTMLAttributes<HTMLSpanElement>, 'onCopy'> {
  code: string;
  prefix?: string;
  copyable?: boolean;
  onCopy?: (code: string) => void;
}

export function MonoCode(rawProps: MonoCodeProps) {
  const props = mergeProps({ prefix: '#', copyable: false }, rawProps);
  const [local, rest] = splitProps(props, ['code', 'prefix', 'copyable', 'onCopy', 'class']);

  const copy = () => {
    const upper = local.code.toUpperCase();
    navigator.clipboard?.writeText(upper);
    local.onCopy?.(upper);
  };

  return (
    <span
      {...rest}
      class={cn(
        'inline-flex items-center gap-1.5 font-mono tabular-nums uppercase tracking-wider font-semibold text-[#131B14]',
        local.class
      )}
    >
      <span>
        {local.prefix}
        {local.code.toUpperCase()}
      </span>
      <Show when={local.copyable}>
        <button
          type="button"
          onClick={copy}
          aria-label={`Salin ${local.code.toUpperCase()}`}
          class="p-1 rounded hover:bg-matcha-100 text-[#435246] inline-flex items-center justify-center"
        >
          <Copy class="w-3.5 h-3.5" />
        </button>
      </Show>
    </span>
  );
}
