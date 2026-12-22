import { For, Show, createMemo, createSignal, mergeProps } from 'solid-js';
import { resolveChartColor } from './palette';
import { bandScale, computeNiceTicks, formatChartNumber, linearScale, safeNumber } from './utils/math';
import { useChartContainer } from './utils/useChartContainer';
import { ChartStateWrapper } from './ChartStateWrapper';
import { ChartHoverCard } from './ChartHoverCard';
import { Legends, type LegendsProps } from './Legends';
import type {
  BaseChartProps,
  CalloutRenderer,
  ChartCalloutData,
  ChartLegendItem,
  HorizontalBarChartData,
  HorizontalBarWithAxisDataPoint,
} from './types';

export interface HorizontalBarChartProps extends BaseChartProps<'root' | 'bar' | 'legend'> {
  data: HorizontalBarChartData[];
  barHeight?: number;
  chartDataTextVariant?: 'part-to-whole' | 'percentage' | 'absolute';
  legendProps?: Partial<LegendsProps>;
}

export function HorizontalBarChart(rawProps: HorizontalBarChartProps) {
  const props = mergeProps(
    { barHeight: 12, chartDataTextVariant: 'part-to-whole' as const, culture: 'id-ID' },
    rawProps
  );

  const charts = () => props.data ?? [];
  const isEmpty = () => charts().length === 0 || charts().every((c) => c.chartData.length === 0);

  return (
    <ChartStateWrapper
      loading={props.loading}
      error={props.error}
      empty={isEmpty()}
      emptyTitle={props.emptyTitle}
      emptyDescription={props.emptyDescription}
      onRetry={props.onRetry}
      variant={props.variant}
      unstyled={props.unstyled}
      class={props.class}
    >
      <div class="space-y-4 min-w-0">
        <For each={charts()}>
          {(chart) => {
            const totalY = createMemo(() =>
              chart.chartData.reduce((acc, d) => acc + Math.max(0, safeNumber(d.horizontalBarChartdata.x, 0)), 0)
            );
            const primary = () => chart.chartData[0];
            const denom = () => {
              const explicitY = primary()?.horizontalBarChartdata.y;
              return explicitY && explicitY > 0 ? explicitY : Math.max(1, totalY());
            };
            const rightText = () => {
              const p = primary();
              if (!p) return '';
              const xVal = safeNumber(p.horizontalBarChartdata.x, 0);
              const dVal = denom();
              if (props.chartDataTextVariant === 'percentage') {
                return `${Math.round((xVal / dVal) * 100)}%`;
              }
              if (props.chartDataTextVariant === 'absolute') {
                return formatChartNumber(xVal, props.culture);
              }
              return `${formatChartNumber(xVal, props.culture)} / ${formatChartNumber(dVal, props.culture)}`;
            };

            return (
              <div class="space-y-1.5 min-w-0">
                <div class="flex items-center justify-between gap-2 text-xs">
                  <span class="font-medium text-[#131B14] truncate">{chart.chartTitle ?? primary()?.legend}</span>
                  <span class="font-mono tabular-nums font-semibold text-[#435246] shrink-0">
                    {rightText()}
                  </span>
                </div>
                <div
                  class="w-full rounded-full bg-matcha-100/70 overflow-hidden flex"
                  style={{ height: `${props.barHeight}px` }}
                >
                  <For each={chart.chartData}>
                    {(item, idx) => {
                      const pct = () =>
                        Math.min(100, Math.max(0, (safeNumber(item.horizontalBarChartdata.x, 0) / denom()) * 100));
                      return (
                        <div
                          title={`${item.legend}: ${formatChartNumber(item.horizontalBarChartdata.x, props.culture)}`}
                          style={{
                            width: `${pct()}%`,
                            'background-color': resolveChartColor(item.color, idx()),
                          }}
                          class="h-full transition-all first:rounded-l-full last:rounded-r-full"
                          onClick={() => item.onClick?.()}
                        />
                      );
                    }}
                  </For>
                </div>
              </div>
            );
          }}
        </For>
      </div>
    </ChartStateWrapper>
  );
}

export interface HorizontalBarChartWithAxisProps extends BaseChartProps<'root' | 'svg' | 'legend'> {
  data: HorizontalBarWithAxisDataPoint[];
  chartTitle?: string;
  barHeight?: number;
  legendProps?: Partial<LegendsProps>;
  onRenderCalloutPerDataPoint?: CalloutRenderer<ChartCalloutData>;
}

export function HorizontalBarChartWithAxis(rawProps: HorizontalBarChartWithAxisProps) {
  const props = mergeProps({ height: 240, barHeight: 20, culture: 'id-ID' }, rawProps);
  const { setRef, width } = useChartContainer(() => props.width);
  const [hoveredIdx, setHoveredIdx] = createSignal<number | null>(null);
  const [selectedLegends, setSelectedLegends] = createSignal<string[]>([]);

  const items = () => props.data ?? [];
  const isEmpty = () => items().length === 0;

  const filteredItems = createMemo(() => {
    const sel = selectedLegends();
    if (sel.length === 0) return items();
    return items().filter((d) => sel.includes(d.legend ?? String(d.y)));
  });

  const legends = createMemo<ChartLegendItem[]>(() => {
    const seen = new Set<string>();
    const out: ChartLegendItem[] = [];
    items().forEach((d, idx) => {
      const title = d.legend ?? String(d.y);
      if (!seen.has(title)) {
        seen.add(title);
        out.push({ title, color: resolveChartColor(d.color, idx), shape: 'rect' });
      }
    });
    return out;
  });

  const maxX = createMemo(() => {
    let m = 0;
    for (const d of filteredItems()) {
      const x = safeNumber(d.x, 0);
      if (x > m) m = x;
    }
    return m;
  });

  const calloutData = createMemo<ChartCalloutData | null>(() => {
    const idx = hoveredIdx();
    if (idx === null) return null;
    const item = filteredItems()[idx];
    if (!item) return null;
    return {
      xLabel: item.yAxisCalloutData ?? String(item.y),
      items: [
        {
          legend: item.legend ?? String(item.y),
          value: item.xAxisCalloutData ?? formatChartNumber(item.x, props.culture),
          color: resolveChartColor(item.color, idx),
        },
      ],
    };
  });

  return (
    <ChartStateWrapper
      title={props.chartTitle}
      loading={props.loading}
      error={props.error}
      empty={isEmpty()}
      emptyTitle={props.emptyTitle}
      emptyDescription={props.emptyDescription}
      onRetry={props.onRetry}
      variant={props.variant}
      unstyled={props.unstyled}
      class={props.class}
    >
      <div ref={setRef} class="relative w-full min-w-0">
        {(() => {
          const m = {
            top: props.margins?.top ?? 12,
            right: props.margins?.right ?? 20,
            bottom: props.margins?.bottom ?? 28,
            left: props.margins?.left ?? 96,
          };
          const w = () => Math.max(220, width());
          const h = () => Math.max(140, props.height);
          const plotW = () => Math.max(40, w() - m.left - m.right);
          const plotH = () => Math.max(40, h() - m.top - m.bottom);
          const ticksInfo = () => computeNiceTicks(0, maxX(), 4);
          const xScale = () => linearScale([0, ticksInfo().max], [m.left, m.left + plotW()]);
          const yBand = () => bandScale(filteredItems().length, [m.top, m.top + plotH()]);

          return (
            <svg
              role="img"
              aria-label={props.chartTitle ?? 'Grafik batang horizontal'}
              viewBox={`0 0 ${w()} ${h()}`}
              class="w-full h-auto overflow-visible select-none"
            >
              <For each={ticksInfo().ticks}>
                {(tick) => {
                  const xPos = () => xScale()(tick);
                  return (
                    <g>
                      <line
                        x1={xPos()}
                        x2={xPos()}
                        y1={m.top}
                        y2={m.top + plotH()}
                        stroke="#EAF3E6"
                        stroke-width="1"
                      />
                      <text
                        x={xPos()}
                        y={m.top + plotH() + 16}
                        text-anchor="middle"
                        class="fill-[#5F6F62] text-[10px] font-mono tabular-nums"
                      >
                        {formatChartNumber(tick, props.culture, true)}
                      </text>
                    </g>
                  );
                }}
              </For>

              <For each={filteredItems()}>
                {(item, idx) => {
                  const bh = () => Math.min(props.barHeight, yBand().bandwidth);
                  const yPos = () => yBand().position(idx()) + (yBand().bandwidth - bh()) / 2;
                  const barW = () => Math.max(0, xScale()(safeNumber(item.x, 0)) - m.left);
                  return (
                    <g>
                      <text
                        x={m.left - 8}
                        y={yPos() + bh() / 2 + 3.5}
                        text-anchor="end"
                        class="fill-[#435246] text-[11px]"
                      >
                        {String(item.y).length > 13 ? `${String(item.y).slice(0, 12)}…` : String(item.y)}
                      </text>
                      <rect
                        x={m.left}
                        y={yPos()}
                        width={barW()}
                        height={bh()}
                        rx="5"
                        ry="5"
                        fill={resolveChartColor(item.color, idx())}
                        opacity={hoveredIdx() === null || hoveredIdx() === idx() ? 1 : 0.65}
                        class="cursor-pointer transition-opacity"
                        onMouseEnter={() => setHoveredIdx(idx())}
                        onMouseLeave={() => setHoveredIdx(null)}
                        onClick={() => item.onClick?.()}
                      />
                    </g>
                  );
                }}
              </For>
            </svg>
          );
        })()}

        <ChartHoverCard
          visible={hoveredIdx() !== null}
          x={width() * 0.45}
          y={20}
          containerWidth={width()}
          data={calloutData()}
          renderCustom={props.onRenderCalloutPerDataPoint}
        />

        <Show when={!props.hideLegend}>
          <Legends
            legends={legends()}
            selectedLegends={selectedLegends()}
            canSelectMultipleLegends
            onChange={setSelectedLegends}
            {...props.legendProps}
          />
        </Show>
      </div>
    </ChartStateWrapper>
  );
}
