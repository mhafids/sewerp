import { mergeProps, For } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface RadioOption {
  value: string;
  label: string;
}

export interface RadioGroupProps {
  name: string;
  value: string;
  options: RadioOption[];
  variant?: 'list' | 'pill';
  onChange: (v: string) => void;
  class?: string;
}

export function RadioGroup(rawProps: RadioGroupProps) {
  const props = mergeProps({ variant: 'list' as const }, rawProps);

  return (
    <div
      role="radiogroup"
      class={cn(props.variant === 'pill' ? 'flex flex-wrap gap-2' : 'space-y-1', props.class)}
    >
      <For each={props.options}>
        {(opt) => (
          <label
            class={cn(
              'inline-flex items-center gap-2 min-h-[44px] px-3 rounded-xl cursor-pointer text-sm select-none',
              props.variant === 'pill' &&
                (props.value === opt.value
                  ? 'bg-matcha-600 text-white font-semibold'
                  : 'bg-white border border-matcha-200 text-[#435246]')
            )}
          >
            <input
              type="radio"
              name={props.name}
              value={opt.value}
              checked={props.value === opt.value}
              onChange={() => props.onChange(opt.value)}
              class={props.variant === 'pill' ? 'sr-only' : 'w-4 h-4 text-matcha-600'}
            />
            <span>{opt.label}</span>
          </label>
        )}
      </For>
    </div>
  );
}
