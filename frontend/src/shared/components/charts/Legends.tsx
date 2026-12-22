import { For, Show, createMemo, createSignal } from 'solid-js';
import { cn } from '@/shared/utils/cn';
import type { ChartLegendItem } from './types';

export interface LegendsProps {
  legends: ChartLegendItem[];
  selectedLegends?: string[];
  canSelectMultipleLegends?: boolean;
  onChange?: (selectedLegends: string[]) => void;
  maxVisible?: number;
  overflowText?: string;
  centerLegends?: boolean;
  class?: string;
  classNames?: {
    root?: string;
    item?: string;
    swatch?: string;
    label?: string;
    overflowBtn?: string;
  };
}

export function Legends(props: LegendsProps) {
  const [expanded, setExpanded] = createSignal(false);

  const visibleLegends = createMemo(() => {
    if (expanded() || !props.maxVisible || props.legends.length <= props.maxVisible) {
      return props.legends;
    }
    return props.legends.slice(0, props.maxVisible);
  });

  const hiddenCount = () => {
    if (!props.maxVisible || expanded() || props.legends.length <= props.maxVisible) return 0;
    return props.legends.length - props.maxVisible;
  };

  const isSelected = (title: string) => {
    if (!props.selectedLegends || props.selectedLegends.length === 0) return false;
    return props.selectedLegends.includes(title);
  };

  const hasAnySelected = () => (props.selectedLegends?.length ?? 0) > 0;

  const handleToggle = (item: ChartLegendItem) => {
    if (item.disabled) return;
    item.action?.();
    if (!props.onChange) return;

    const current = props.selectedLegends ?? [];
    if (props.canSelectMultipleLegends) {
      const next = current.includes(item.title)
        ? current.filter((t) => t !== item.title)
        : [...current, item.title];
      props.onChange(next);
    } else {
      const next = current.includes(item.title) && current.length === 1 ? [] : [item.title];
      props.onChange(next);
    }
  };

  return (
    <Show when={props.legends.length > 0}>
      <div
        role="list"
        aria-label="Legenda grafik"
        class={cn(
          'flex flex-wrap items-center gap-1.5 pt-3',
          props.centerLegends && 'justify-center',
          props.class,
          props.classNames?.root
        )}
      >
        <For each={visibleLegends()}>
          {(item) => {
            const active = () => isSelected(item.title);
            const dimmed = () => hasAnySelected() && !active();
            return (
              <button
                type="button"
                role="listitem"
                disabled={item.disabled}
                aria-pressed={active()}
                onClick={() => handleToggle(item)}
                onMouseEnter={() => item.hoverAction?.()}
                onMouseLeave={() => item.onMouseOutAction?.()}
                class={cn(
                  'inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-medium transition-opacity border border-transparent',
                  'hover:bg-matcha-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-matcha-500',
                  active() && 'bg-matcha-100/80 border-matcha-300 text-matcha-900 font-semibold',
                  dimmed() && 'opacity-45',
                  item.disabled && 'opacity-40 cursor-not-allowed',
                  props.classNames?.item
                )}
              >
                <span
                  aria-hidden="true"
                  style={{ 'background-color': item.color }}
                  class={cn(
                    'shrink-0',
                    item.shape === 'circle'
                      ? 'w-2.5 h-2.5 rounded-full'
                      : item.shape === 'line'
                        ? 'w-3 h-0.5 rounded-full'
                        : 'w-2.5 h-2.5 rounded-sm',
                    props.classNames?.swatch
                  )}
                />
                <span class={cn('text-[#435246] truncate max-w-[160px]', props.classNames?.label)}>
                  {item.title}
                </span>
              </button>
            );
          }}
        </For>

        <Show when={hiddenCount() > 0}>
          <button
            type="button"
            onClick={() => setExpanded(true)}
            class={cn(
              'px-2 py-1 rounded-lg text-xs font-semibold text-matcha-700 hover:bg-matcha-50',
              props.classNames?.overflowBtn
            )}
          >
            {props.overflowText ?? `+${hiddenCount()} lainnya`}
          </button>
        </Show>
      </div>
    </Show>
  );
}
