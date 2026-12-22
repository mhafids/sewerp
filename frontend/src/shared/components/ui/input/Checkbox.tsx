import { Show } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface CheckboxProps {
  label?: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
  disabled?: boolean;
  class?: string;
}

export function Checkbox(props: CheckboxProps) {
  return (
    <label
      class={cn(
        'inline-flex items-center gap-2.5 min-h-[44px] cursor-pointer select-none',
        props.disabled && 'opacity-50 pointer-events-none',
        props.class
      )}
    >
      <input
        type="checkbox"
        checked={props.checked}
        disabled={props.disabled}
        onChange={(e) => {
          if (!props.disabled) props.onChange(e.currentTarget.checked);
        }}
        class="w-5 h-5 rounded border-matcha-300 text-matcha-600 focus:ring-matcha-500"
      />
      <Show when={props.label}>
        <span class="text-sm text-[#131B14]">{props.label}</span>
      </Show>
    </label>
  );
}
