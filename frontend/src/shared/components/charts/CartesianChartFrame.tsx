import { For, Show, createMemo, type JSX } from 'solid-js';
import { computeNiceTicks, formatChartNumber, linearScale } from './utils/math';
import type { ChartMargins } from './types';

export interface CartesianLayout {
  width: number;
  height: number;
  plotWidth: number;
  plotHeight: number;
  margins: Required<ChartMargins>;
  yMin: number;
  yMax: number;
  yTicks: number[];
  yScale: (val: number) => number;
}

export interface CartesianChartFrameProps {
  width: number;
  height: number;
  margins?: ChartMargins | undefined;
  yMinValue?: number | undefined;
  yMaxValue?: number | undefined;
  dataMinY: number;
  dataMaxY: number;
  xLabels: string[];
  culture?: string | undefined;
  yAxisTickFormat?: ((val: number) => string) | undefined;
  hideYAxis?: boolean | undefined;
  hideXAxis?: boolean | undefined;
  ariaLabel?: string | undefined;
  children: (layout: CartesianLayout) => JSX.Element;
}

export function CartesianChartFrame(props: CartesianChartFrameProps) {
  const margins = (): Required<ChartMargins> => ({
    top: props.margins?.top ?? 16,
    right: props.margins?.right ?? 16,
    bottom: props.margins?.bottom ?? 34,
    left: props.margins?.left ?? 52,
  });

  const layout = createMemo<CartesianLayout>(() => {
    const m = margins();
    const w = Math.max(200, props.width);
    const h = Math.max(140, props.height);
    const plotWidth = Math.max(40, w - m.left - m.right);
    const plotHeight = Math.max(40, h - m.top - m.bottom);

    const rawMin = props.yMinValue ?? Math.min(0, props.dataMinY);
    const rawMax = props.yMaxValue ?? Math.max(0, props.dataMaxY);
    const { min, max, ticks } = computeNiceTicks(rawMin, rawMax, 5);
    const yScale = linearScale([min, max], [m.top + plotHeight, m.top]);

    return {
      width: w,
      height: h,
      plotWidth,
      plotHeight,
      margins: m,
      yMin: min,
      yMax: max,
      yTicks: ticks,
      yScale,
    };
  });

  const visibleXStep = () => {
    const count = props.xLabels.length;
    if (count <= 1) return 1;
    const maxLabels = Math.max(2, Math.floor(layout().plotWidth / 56));
    return Math.max(1, Math.ceil(count / maxLabels));
  };

  return (
    <svg
      role="img"
      aria-label={props.ariaLabel ?? 'Grafik data'}
      viewBox={`0 0 ${layout().width} ${layout().height}`}
      class="w-full h-auto overflow-visible select-none"
    >
      {/* Horizontal Gridlines & Y-Axis Ticks */}
      <For each={layout().yTicks}>
        {(tick) => {
          const yPos = () => layout().yScale(tick);
          const label = () =>
            props.yAxisTickFormat
              ? props.yAxisTickFormat(tick)
              : formatChartNumber(tick, props.culture ?? 'id-ID', true);
          return (
            <g>
              <line
                x1={layout().margins.left}
                x2={layout().margins.left + layout().plotWidth}
                y1={yPos()}
                y2={yPos()}
                stroke="#EAF3E6"
                stroke-width="1"
              />
              <Show when={!props.hideYAxis}>
                <text
                  x={layout().margins.left - 8}
                  y={yPos() + 3.5}
                  text-anchor="end"
                  class="fill-[#5F6F62] text-[10px] font-mono tabular-nums"
                >
                  {label()}
                </text>
              </Show>
            </g>
          );
        }}
      </For>

      {/* Baseline X-axis */}
      <line
        x1={layout().margins.left}
        x2={layout().margins.left + layout().plotWidth}
        y1={layout().margins.top + layout().plotHeight}
        y2={layout().margins.top + layout().plotHeight}
        stroke="#C8E0BE"
        stroke-width="1"
      />

      {/* Chart Series Layer */}
      {props.children(layout())}

      {/* X-Axis Labels */}
      <Show when={!props.hideXAxis && props.xLabels.length > 0}>
        <For each={props.xLabels}>
          {(label, idx) => {
            const showLabel = () => idx() % visibleXStep() === 0 || idx() === props.xLabels.length - 1;
            const xPos = () => {
              const count = props.xLabels.length;
              if (count <= 1) return layout().margins.left + layout().plotWidth / 2;
              return layout().margins.left + (idx() / (count - 1)) * layout().plotWidth;
            };
            return (
              <Show when={showLabel()}>
                <text
                  x={xPos()}
                  y={layout().margins.top + layout().plotHeight + 18}
                  text-anchor="middle"
                  class="fill-[#5F6F62] text-[10px]"
                >
                  {label.length > 10 ? `${label.slice(0, 9)}…` : label}
                </text>
              </Show>
            );
          }}
        </For>
      </Show>
    </svg>
  );
}
