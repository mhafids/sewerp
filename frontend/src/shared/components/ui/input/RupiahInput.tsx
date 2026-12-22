import { splitProps } from 'solid-js';
import { TextInput, type TextInputProps } from './TextInput';
import { parseRupiahInput } from '@/shared/utils/currency';

export interface RupiahInputProps
  extends Omit<TextInputProps, 'type' | 'value' | 'onInput' | 'prefix'> {
  value: number;
  onValueChange: (value: number) => void;
}

const numberFormatter = new Intl.NumberFormat('id-ID', {
  maximumFractionDigits: 0,
});

export function formatRupiahDigits(amount: number): string {
  if (!Number.isFinite(amount) || amount <= 0) return amount === 0 ? '0' : '';
  return numberFormatter.format(Math.trunc(amount));
}

export function RupiahInput(props: RupiahInputProps) {
  const [local, rest] = splitProps(props, ['value', 'onValueChange', 'classNames']);

  const displayValue = () => formatRupiahDigits(local.value);

  return (
    <TextInput
      {...rest}
      type="text"
      inputMode="numeric"
      prefix={<span class="text-xs font-semibold text-[#5F6F62]">Rp</span>}
      value={displayValue()}
      onInput={(e) => {
        const numeric = parseRupiahInput(e.currentTarget.value);
        local.onValueChange(numeric);
      }}
      classNames={{
        ...local.classNames,
        input: `font-mono tabular-nums ${local.classNames?.input ?? ''}`.trim(),
      }}
    />
  );
}
