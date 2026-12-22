import { For, Show, createMemo, createSignal, mergeProps } from 'solid-js';
import { resolveChartColor } from './palette';
import { bandScale, formatChartNumber, safeNumber } from './utils/math';
import { useChartContainer } from './utils/useChartContainer';
import { ChartStateWrapper } from './ChartStateWrapper';
import { CartesianChartFrame } from './CartesianChartFrame';
import { ChartHoverCard } from './ChartHoverCard';
import { Legends, type LegendsProps } from './Legends';
import type {
  BaseChartProps,
  CalloutRenderer,
  ChartCalloutData,
  ChartLegendItem,
  VerticalBarDataPoint,
} from './types';

export interface VerticalBarChartProps extends BaseChartProps<'root' | 'svg' | 'legend'> {
  data: VerticalBarDataPoint[];
  chartTitle?: string;
  barWidth?: number;
  yMinValue?: number;
  yMaxValue?: number;
  yAxisTickFormat?: (val: number) => string;
  showBarLabels?: boolean;
  legendProps?: Partial<LegendsProps>;
  onRenderCalloutPerDataPoint?: CalloutRenderer<ChartCalloutData>;
}

export function VerticalBarChart(rawProps: VerticalBarChartProps) {
  const props = mergeProps({ height: 260, culture: 'id-ID', showBarLabels: false }, rawProps);
  const { setRef, width } = useChartContainer(() => props.width);
  const [hoveredIdx, setHoveredIdx] = createSignal<number | null>(null);
  const [selectedLegends, setSelectedLegends] = createSignal<string[]>([]);

  const items = () => props.data ?? [];
  const isEmpty = () => items().length === 0;

  const filteredItems = createMemo(() => {
    const sel = selectedLegends();
    if (sel.length === 0) return items();
    return items().filter((d) => sel.includes(d.legend ?? String(d.x)));
  });

  const maxY = createMemo(() => {
    let m = 0;
    for (const d of filteredItems()) {
      const y = safeNumber(d.y, 0);
      if (y > m) m = y;
    }
    return m;
  });

  const legends = createMemo<ChartLegendItem[]>(() => {
    const seen = new Set<string>();
    const out: ChartLegendItem[] = [];
    items().forEach((d, idx) => {
      const title = d.legend ?? String(d.x);
      if (!seen.has(title)) {
        seen.add(title);
        out.push({ title, color: resolveChartColor(d.color, idx), shape: 'rect' });
      }
    });
    return out;
  });

  const calloutData = createMemo<ChartCalloutData | null>(() => {
    const idx = hoveredIdx();
    if (idx === null) return null;
    const item = filteredItems()[idx];
    if (!item) return null;
    return {
      xLabel: item.xAxisCalloutData ?? String(item.x),
      items: [
        {
          legend: item.legend ?? String(item.x),
          value: item.yAxisCalloutData ?? formatChartNumber(item.y, props.culture),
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
        <CartesianChartFrame
          width={width()}
          height={props.height}
          margins={props.margins}
          yMinValue={props.yMinValue ?? 0}
          yMaxValue={props.yMaxValue}
          dataMinY={0}
          dataMaxY={maxY()}
          xLabels={filteredItems().map((d) => String(d.x))}
          culture={props.culture}
          yAxisTickFormat={props.yAxisTickFormat}
          ariaLabel={props.chartTitle ?? 'Grafik batang vertikal'}
        >
          {(layout) => {
            const band = bandScale(filteredItems().length, [
              layout.margins.left,
              layout.margins.left + layout.plotWidth,
            ]);
            const bw = () =>
              props.barWidth ? Math.min(props.barWidth, band.bandwidth) : Math.min(40, band.bandwidth);
            const baselineY = layout.margins.top + layout.plotHeight;

            return (
              <g>
                <For each={filteredItems()}>
                  {(item, idx) => {
                    const yVal = () => safeNumber(item.y, 0);
                    const barTop = () => layout.yScale(yVal());
                    const barHeight = () => Math.max(0, baselineY - barTop());
                    const xPos = () => band.position(idx()) + (band.bandwidth - bw()) / 2;
                    const color = () => resolveChartColor(item.color, idx());

                    return (
                      <g>
                        <rect
                          x={xPos()}
                          y={barTop()}
                          width={bw()}
                          height={barHeight()}
                          rx="6"
                          ry="6"
                          fill={color()}
                          opacity={hoveredIdx() === null || hoveredIdx() === idx() ? 1 : 0.65}
                          class="cursor-pointer transition-opacity"
                          onMouseEnter={() => setHoveredIdx(idx())}
                          onMouseLeave={() => setHoveredIdx(null)}
                          onClick={() => item.onClick?.()}
                        />
                        <Show when={props.showBarLabels && barHeight() > 14}>
                          <text
                            x={xPos() + bw() / 2}
                            y={barTop() - 5}
                            text-anchor="middle"
                            class="fill-[#435246] text-[10px] font-mono tabular-nums"
                          >
                            {formatChartNumber(yVal(), props.culture, true)}
                          </text>
                        </Show>
                      </g>
                    );
                  }}
                </For>
              </g>
            );
          }}
        </CartesianChartFrame>

        <ChartHoverCard
          visible={hoveredIdx() !== null}
          x={
            hoveredIdx() !== null
              ? ((hoveredIdx()! + 0.5) / Math.max(1, filteredItems().length)) * width()
              : width() / 2
          }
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
