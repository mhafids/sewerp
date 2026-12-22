import { mergeProps, splitProps, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function formatRupiah(amount: number): string {
  const safe = Number.isFinite(amount) ? Math.trunc(amount) : 0;
  return `Rp ${safe.toLocaleString('id-ID')}`;
}

export interface CurrencyTextProps extends JSX.HTMLAttributes<HTMLSpanElement> {
  amount: number;
  showSign?: boolean;
  tone?: 'default' | 'positive' | 'danger';
}

export function CurrencyText(rawProps: CurrencyTextProps) {
  const props = mergeProps({ showSign: false, tone: 'default' as const }, rawProps);
  const [local, rest] = splitProps(props, ['amount', 'showSign', 'tone', 'class']);

  const formatted = () => {
    const safe = Number.isFinite(local.amount) ? local.amount : 0;
    const abs = formatRupiah(Math.abs(safe));
    if (!local.showSign) return safe < 0 ? `-${abs}` : abs;
    return safe > 0 ? `+${abs}` : safe < 0 ? `-${abs}` : abs;
  };

  return (
    <span
      {...rest}
      class={cn(
        'font-mono tabular-nums whitespace-nowrap',
        local.tone === 'positive' && 'text-emerald-600',
        local.tone === 'danger' && 'text-rose-600',
        local.class
      )}
    >
      {formatted()}
    </span>
  );
}
