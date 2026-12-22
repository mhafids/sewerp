import { For, Show, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';
import { clamp } from './utils/math';
import type { ChartCalloutData } from './types';

export interface ChartHoverCardProps {
  visible: boolean;
  x: number;
  y: number;
  containerWidth: number;
  data: ChartCalloutData | null;
  renderCustom?: (data: ChartCalloutData) => JSX.Element;
  class?: string;
}

export function ChartHoverCard(props: ChartHoverCardProps) {
  const leftPx = () => {
    const maxLeft = Math.max(8, props.containerWidth - 190);
    return clamp(props.x + 12, 8, maxLeft);
  };

  const topPx = () => Math.max(8, props.y - 12);

  return (
    <Show when={props.visible && props.data}>
      {(callout) => (
        <div
          role="status"
          aria-live="polite"
          style={{
            left: `${leftPx()}px`,
            top: `${topPx()}px`,
          }}
          class={cn(
            'absolute z-40 pointer-events-none min-w-[140px] max-w-[220px] rounded-xl px-3 py-2 text-xs',
            'acrylic-overlay shadow-acrylic-md text-[#131B14]',
            props.class
          )}
        >
          <Show
            when={!props.renderCustom}
            fallback={props.renderCustom!(callout())}
          >
            <Show when={callout().xLabel}>
              <div class="font-semibold text-[#131B14] pb-1 mb-1 border-b border-matcha-100 truncate">
                {callout().xLabel}
              </div>
            </Show>
            <div class="space-y-1">
              <For each={callout().items}>
                {(item) => (
                  <div class="flex items-center justify-between gap-3">
                    <span class="flex items-center gap-1.5 text-[#435246] truncate">
                      <Show when={item.color}>
                        <span
                          class="w-2 h-2 rounded-full shrink-0"
                          style={{ 'background-color': item.color }}
                        />
                      </Show>
                      <span class="truncate">{item.legend}</span>
                    </span>
                    <span class="font-mono tabular-nums font-semibold text-[#131B14] shrink-0">
                      {item.value}
                    </span>
                  </div>
                )}
              </For>
            </div>
          </Show>
        </div>
      )}
    </Show>
  );
}
