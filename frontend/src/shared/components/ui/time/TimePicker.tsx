import { mergeProps, For, Show } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface TimePickerProps {
  label?: string;
  value: string;
  presets?: string[];
  onChange: (t: string) => void;
  class?: string;
}

export function TimePicker(rawProps: TimePickerProps) {
  const props = mergeProps({ presets: ['08:00', '12:00', '17:00'] }, rawProps);

  return (
    <div class={cn('space-y-1.5 min-w-0', props.class)}>
      <Show when={props.label}>
        <label class="block text-sm font-medium text-[#435246]">{props.label}</label>
      </Show>
      <input
        type="time"
        value={props.value}
        onInput={(e) => props.onChange(e.currentTarget.value)}
        class="w-full h-12 md:h-10 px-3.5 rounded-xl md:rounded-lg border border-matcha-200 bg-white/90 text-base md:text-sm font-mono tabular-nums"
      />
      <div class="flex flex-wrap gap-1.5">
        <For each={props.presets}>
          {(p) => (
            <button
              type="button"
              onClick={() => props.onChange(p)}
              class="h-9 px-3 rounded-lg bg-matcha-100 text-matcha-800 font-mono text-xs font-semibold"
            >
              {p}
            </button>
          )}
        </For>
      </div>
    </div>
  );
}
