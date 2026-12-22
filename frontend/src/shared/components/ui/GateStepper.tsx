import { mergeProps, For, Show, type JSX } from 'solid-js';
import { Check, Lock } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface GateStep {
  id: string;
  label: string;
  status: 'completed' | 'active' | 'pending' | 'blocked';
  description?: string;
}

export const DEFAULT_RELEASE_GATES: GateStep[] = [
  { id: '1', label: '1. Konfirmasi', status: 'completed' },
  { id: '2', label: '2. Desain ACC', status: 'completed' },
  { id: '3', label: '3. DP 50%', status: 'active' },
  { id: '4', label: '4. Produksi', status: 'pending' },
  { id: '5', label: '5. Pengiriman', status: 'pending' },
];

export interface GateStepperProps {
  title?: string;
  steps?: GateStep[];
  orientation?: 'responsive' | 'vertical' | 'horizontal';
  renderStep?: (step: GateStep, idx: number) => JSX.Element;
  onStepClick?: (step: GateStep) => void;
  class?: string;
  classNames?: { root?: string; title?: string; list?: string };
}

export function GateStepper(rawProps: GateStepperProps) {
  const props = mergeProps(
    { title: 'Alur Gerbang Rilis', steps: DEFAULT_RELEASE_GATES, orientation: 'responsive' as const },
    rawProps
  );

  return (
    <section class={cn('acrylic-card rounded-2xl p-4 min-w-0', props.class, props.classNames?.root)}>
      <h2 class={cn('text-sm font-semibold text-[#131B14] mb-3', props.classNames?.title)}>{props.title}</h2>
      <ol
        class={cn(
          'flex gap-3',
          props.orientation === 'vertical'
            ? 'flex-col'
            : props.orientation === 'horizontal'
              ? 'flex-row overflow-x-auto no-scrollbar'
              : 'flex-col md:flex-row md:items-start',
          props.classNames?.list
        )}
      >
        <For each={props.steps}>
          {(step, idx) => (
            <Show when={!props.renderStep} fallback={props.renderStep!(step, idx())}>
              <li
                onClick={() => props.onStepClick?.(step)}
                class={cn('flex items-center gap-2.5 flex-1 min-w-0', props.onStepClick && 'cursor-pointer')}
              >
                <span
                  class={cn(
                    'w-7 h-7 rounded-full flex items-center justify-center text-xs font-bold shrink-0',
                    step.status === 'completed'
                      ? 'bg-matcha-600 text-white'
                      : step.status === 'active'
                        ? 'bg-matcha-100 text-matcha-800 ring-2 ring-matcha-500'
                        : step.status === 'blocked'
                          ? 'bg-rose-100 text-rose-700 ring-1 ring-rose-300'
                          : 'bg-slate-100 text-slate-500'
                  )}
                >
                  <Show
                    when={step.status === 'completed'}
                    fallback={step.status === 'blocked' ? <Lock class="w-3.5 h-3.5" /> : idx() + 1}
                  >
                    <Check class="w-3.5 h-3.5" />
                  </Show>
                </span>
                <div class="min-w-0">
                  <span class="block text-xs font-medium text-[#131B14] truncate">{step.label}</span>
                  <Show when={step.description}>
                    <span class="block text-[11px] text-[#5F6F62] truncate">{step.description}</span>
                  </Show>
                </div>
              </li>
            </Show>
          )}
        </For>
      </ol>
    </section>
  );
}
