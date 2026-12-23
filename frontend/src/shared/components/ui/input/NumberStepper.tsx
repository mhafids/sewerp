import { mergeProps, For, Show } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export interface NumberStepperProps {
  value: number;
  min?: number;
  max?: number;
  presets?: number[];
  onChange: (v: number) => void;
  class?: string;
}

export function NumberStepper(rawProps: NumberStepperProps) {
  const props = mergeProps({ min: 0, max: Infinity, presets: [] as number[] }, rawProps);

  const update = (next: number) => {
    const clamped = Math.min(props.max, Math.max(props.min, next));
    props.onChange(clamped);
  };

  return (
    <div class={cn('space-y-2 min-w-0', props.class)}>
      <div class="flex items-center gap-2">
        <button
          type="button"
          aria-label="Kurangi"
          onClick={() => update(props.value - 1)}
          disabled={props.value <= props.min}
          class="h-12 md:h-10 min-w-[48px] rounded-xl border border-matcha-200 bg-white font-bold text-lg inline-flex items-center justify-center disabled:opacity-40"
        >
          -
        </button>
        <input
          type="number"
          value={props.value}
          onInput={(e) => update(Number(e.currentTarget.value) || 0)}
          class="h-12 md:h-10 w-20 text-center font-mono tabular-nums text-base md:text-sm rounded-xl border border-matcha-200 bg-white"
        />
        <button
          type="button"
          aria-label="Tambah"
          onClick={() => update(props.value + 1)}
          disabled={props.value >= props.max}
          class="h-12 md:h-10 min-w-[48px] rounded-xl border border-matcha-200 bg-white font-bold text-lg inline-flex items-center justify-center disabled:opacity-40"
        >
          +
        </button>
      </div>
      <Show when={props.presets.length > 0}>
        <div class="flex flex-wrap gap-2">
          <For each={props.presets}>
            {(step) => (
              <button
                type="button"
                onClick={() => update(props.value + step)}
                class="h-12 md:h-10 min-w-[64px] px-4 rounded-xl bg-matcha-100 text-matcha-800 font-mono font-bold inline-flex items-center justify-center"
              >
                +{step}
              </button>
            )}
          </For>
        </div>
      </Show>
    </div>
  );
}
