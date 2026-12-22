import { For, Show, createMemo, mergeProps } from 'solid-js';
import { cn } from '@/shared/utils/cn';
import { buildAreaPath, buildPolylinePath, linearScale, safeNumber } from './utils/math';
import type { SparklineDataPoint } from './types';

export interface SparklineProps {
  data: Array<number | SparklineDataPoint>;
  plotType?: 'line' | 'bar';
  color?: string;
  width?: number;
  height?: number;
  opaque?: boolean;
  valueText?: string;
  ariaLabel?: string;
  class?: string;
}

export function Sparkline(rawProps: SparklineProps) {
  const props = mergeProps(
    { plotType: 'line' as const, color: '#3F6F34', width: 96, height: 28, opaque: true },
    rawProps
  );

  const values = createMemo(() =>
    (props.data ?? []).map((d) => (typeof d === 'number' ? safeNumber(d, 0) : safeNumber(d.y, 0)))
  );

  const points = createMemo(() => {
    const vals = values();
    if (vals.length === 0) return [];
    const min = Math.min(...vals);
    const max = Math.max(...vals);
    const yScale = linearScale(min === max ? [min - 1, max + 1] : [min, max], [props.height - 3, 3]);
    return vals.map((v, idx) => ({
      x: vals.length <= 1 ? props.width / 2 : (idx / (vals.length - 1)) * (props.width - 4) + 2,
      y: yScale(v),
    }));
  });

  return (
    <div class={cn('inline-flex items-center gap-2 min-w-0', props.class)}>
      <Show when={values().length > 0}>
        <svg
          role="img"
          aria-label={props.ariaLabel ?? 'Sparkline'}
          width={props.width}
          height={props.height}
          viewBox={`0 0 ${props.width} ${props.height}`}
          class="shrink-0 overflow-visible"
        >
          <Show
            when={props.plotType === 'line'}
            fallback={
              <For each={values()}>
                {(val, idx) => {
                  const vals = values();
                  const max = Math.max(1, ...vals);
                  const bw = Math.max(2, (props.width - 4) / vals.length - 2);
                  const bh = Math.max(2, (Math.max(0, val) / max) * (props.height - 4));
                  const xPos = 2 + idx() * ((props.width - 4) / vals.length);
                  return (
                    <rect
                      x={xPos}
                      y={props.height - 2 - bh}
                      width={bw}
                      height={bh}
                      rx="1.5"
                      fill={props.color}
                    />
                  );
                }}
              </For>
            }
          >
            <Show when={props.opaque}>
              <path
                d={buildAreaPath(points(), props.height - 2, false)}
                fill={props.color}
                fill-opacity="0.14"
              />
            </Show>
            <path
              d={buildPolylinePath(points(), false)}
              fill="none"
              stroke={props.color}
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </Show>
        </svg>
      </Show>
      <Show when={props.valueText}>
        <span class="text-xs font-mono tabular-nums font-semibold text-[#131B14]">{props.valueText}</span>
      </Show>
    </div>
  );
}
