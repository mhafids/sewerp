import { For, Show, createMemo, mergeProps } from 'solid-js';
import { resolveChartColor } from './palette';
import { clamp, describeArc, formatChartNumber, safeNumber } from './utils/math';
import { ChartStateWrapper } from './ChartStateWrapper';
import { Legends } from './Legends';
import type { BaseChartProps, ChartLegendItem, GaugeSegment } from './types';

export interface GaugeChartProps extends BaseChartProps<'root' | 'svg' | 'legend'> {
  chartValue: number;
  min?: number;
  max?: number;
  chartTitle?: string;
  sublabel?: string;
  segments?: GaugeSegment[];
  hideMinMax?: boolean;
  color?: string;
}

export function GaugeChart(rawProps: GaugeChartProps) {
  const props = mergeProps(
    { min: 0, max: 100, width: 240, height: 150, hideMinMax: false, culture: 'id-ID' },
    rawProps
  );

  const minVal = () => safeNumber(props.min, 0);
  const maxVal = () => Math.max(minVal() + 1, safeNumber(props.max, 100));
  const clampedValue = () => clamp(safeNumber(props.chartValue, minVal()), minVal(), maxVal());
  const ratio = () => (clampedValue() - minVal()) / (maxVal() - minVal());

  const segments = createMemo(() => {
    if (props.segments && props.segments.length > 0) {
      const total = Math.max(
        1e-6,
        props.segments.reduce((sum, s) => sum + Math.max(0, safeNumber(s.size, 0)), 0)
      );
      let cur = -90;
      return props.segments.map((seg, idx) => {
        const span = (Math.max(0, safeNumber(seg.size, 0)) / total) * 180;
        const start = cur;
        const end = cur + span;
        cur = end;
        return {
          legend: seg.legend,
          start,
          end,
          color: resolveChartColor(seg.color, idx),
        };
      });
    }
    return [
      {
        legend: props.chartTitle ?? 'Progres',
        start: -90,
        end: -90 + ratio() * 180,
        color: props.color ?? '#3F6F34',
      },
    ];
  });

  const legends = createMemo<ChartLegendItem[]>(() =>
    (props.segments ?? []).map((seg, idx) => ({
      title: seg.legend,
      color: resolveChartColor(seg.color, idx),
      shape: 'rect',
    }))
  );

  const needleAngleRad = () => ((-90 + ratio() * 180 - 90) * Math.PI) / 180;

  return (
    <ChartStateWrapper
      title={props.chartTitle}
      loading={props.loading}
      error={props.error}
      empty={false}
      onRetry={props.onRetry}
      variant={props.variant}
      unstyled={props.unstyled}
      class={props.class}
    >
      <div class="flex flex-col items-center min-w-0">
        {(() => {
          const w = props.width;
          const h = props.height;
          const cx = w / 2;
          const cy = h - 26;
          const radius = Math.min(w / 2 - 20, cy - 14);
          const needleLen = radius - 10;
          const nx = () => cx + needleLen * Math.cos(needleAngleRad());
          const ny = () => cy + needleLen * Math.sin(needleAngleRad());

          return (
            <svg
              role="img"
              aria-label={props.chartTitle ?? `Gauge ${clampedValue()}`}
              width={w}
              height={h}
              viewBox={`0 0 ${w} ${h}`}
              class="overflow-visible select-none"
            >
              {/* Background Track */}
              <path
                d={describeArc(cx, cy, radius, -90, 90)}
                fill="none"
                stroke="#EAF3E6"
                stroke-width="14"
                stroke-linecap="round"
              />

              {/* Segments */}
              <For each={segments()}>
                {(seg) => (
                  <path
                    d={describeArc(cx, cy, radius, seg.start, seg.end)}
                    fill="none"
                    stroke={seg.color}
                    stroke-width="14"
                    stroke-linecap={props.segments ? 'butt' : 'round'}
                  />
                )}
              </For>

              {/* Needle */}
              <line
                x1={cx}
                y1={cy}
                x2={nx()}
                y2={ny()}
                stroke="#131B14"
                stroke-width="2.5"
                stroke-linecap="round"
              />
              <circle cx={cx} cy={cy} r="4.5" fill="#131B14" />

              {/* Center Value */}
              <text
                x={cx}
                y={cy + 20}
                text-anchor="middle"
                class="fill-[#131B14] text-base font-bold font-mono tabular-nums"
              >
                {formatChartNumber(clampedValue(), props.culture)}
                <Show when={props.sublabel}>
                  <tspan class="fill-[#5F6F62] text-xs font-normal"> {props.sublabel}</tspan>
                </Show>
              </text>

              {/* Min / Max */}
              <Show when={!props.hideMinMax}>
                <text
                  x={cx - radius}
                  y={cy + 16}
                  text-anchor="middle"
                  class="fill-[#5F6F62] text-[10px] font-mono tabular-nums"
                >
                  {formatChartNumber(minVal(), props.culture)}
                </text>
                <text
                  x={cx + radius}
                  y={cy + 16}
                  text-anchor="middle"
                  class="fill-[#5F6F62] text-[10px] font-mono tabular-nums"
                >
                  {formatChartNumber(maxVal(), props.culture)}
                </text>
              </Show>
            </svg>
          );
        })()}

        <Show when={!props.hideLegend && legends().length > 0}>
          <Legends legends={legends()} centerLegends />
        </Show>
      </div>
    </ChartStateWrapper>
  );
}
