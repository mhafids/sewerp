import { For, Show, createMemo, createSignal, mergeProps } from 'solid-js';
import { resolveChartColor } from './palette';
import { buildAreaPath, buildPolylinePath, formatChartNumber, safeNumber } from './utils/math';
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
  LineChartData,
} from './types';

export interface AreaChartProps extends BaseChartProps<'root' | 'svg' | 'legend'> {
  data: LineChartData;
  mode?: 'layered' | 'stacked';
  yMinValue?: number;
  yMaxValue?: number;
  yAxisTickFormat?: (val: number) => string;
  smooth?: boolean;
  legendProps?: Partial<LegendsProps>;
  onRenderCalloutPerDataPoint?: CalloutRenderer<ChartCalloutData>;
}

export function AreaChart(rawProps: AreaChartProps) {
  const props = mergeProps(
    { height: 260, mode: 'layered' as const, smooth: true, culture: 'id-ID' },
    rawProps
  );
  const { setRef, width } = useChartContainer(() => props.width);
  const [selectedLegends, setSelectedLegends] = createSignal<string[]>([]);
  const [hoveredIdx, setHoveredIdx] = createSignal<number | null>(null);

  const seriesList = () => props.data?.lineChartData ?? [];
  const isEmpty = () => seriesList().length === 0 || seriesList().every((s) => s.data.length === 0);

  const visibleSeries = createMemo(() => {
    const sel = selectedLegends();
    const list = seriesList();
    if (sel.length === 0) return list;
    return list.filter((s) => sel.includes(s.legend));
  });

  const xLabels = createMemo(() => {
    const first = seriesList()[0];
    if (!first) return [];
    return first.data.map((d) =>
      d.x instanceof Date ? d.x.toLocaleDateString(props.culture) : String(d.x)
    );
  });

  const dataExtent = createMemo(() => {
    const list = visibleSeries();
    if (list.length === 0) return { min: 0, max: 10 };
    if (props.mode === 'stacked') {
      const len = list[0]?.data.length ?? 0;
      let maxSum = 0;
      for (let i = 0; i < len; i++) {
        let sum = 0;
        for (const s of list) sum += Math.max(0, safeNumber(s.data[i]?.y, 0));
        if (sum > maxSum) maxSum = sum;
      }
      return { min: 0, max: maxSum };
    }
    let minY = Infinity;
    let maxY = -Infinity;
    for (const s of list) {
      for (const pt of s.data) {
        const y = safeNumber(pt.y, 0);
        if (y < minY) minY = y;
        if (y > maxY) maxY = y;
      }
    }
    return Number.isFinite(minY) ? { min: minY, max: maxY } : { min: 0, max: 10 };
  });

  const legends = createMemo<ChartLegendItem[]>(() =>
    seriesList().map((s, idx) => ({
      title: s.legend,
      color: resolveChartColor(s.color, idx),
      shape: 'rect',
    }))
  );

  const calloutData = createMemo<ChartCalloutData | null>(() => {
    const idx = hoveredIdx();
    if (idx === null) return null;
    return {
      xLabel: xLabels()[idx] ?? '',
      items: visibleSeries()
        .map((s, sIdx) => {
          const pt = s.data[idx];
          if (!pt) return null;
          return {
            legend: s.legend,
            value: pt.yAxisCalloutData ?? formatChartNumber(pt.y, props.culture),
            color: resolveChartColor(s.color, sIdx),
          };
        })
        .filter((x): x is NonNullable<typeof x> => x !== null),
    };
  });

  return (
    <ChartStateWrapper
      title={props.data?.chartTitle}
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
          yMinValue={props.yMinValue}
          yMaxValue={props.yMaxValue}
          dataMinY={dataExtent().min}
          dataMaxY={dataExtent().max}
          xLabels={xLabels()}
          culture={props.culture}
          yAxisTickFormat={props.yAxisTickFormat}
          ariaLabel={props.data?.chartTitle ?? 'Grafik area'}
        >
          {(layout) => {
            const xAt = (idx: number, total: number) =>
              total <= 1
                ? layout.margins.left + layout.plotWidth / 2
                : layout.margins.left + (idx / (total - 1)) * layout.plotWidth;
            const baselineY = layout.margins.top + layout.plotHeight;

            return (
              <g>
                <defs>
                  <For each={visibleSeries()}>
                    {(series, sIdx) => {
                      const color = () => resolveChartColor(series.color, sIdx());
                      return (
                        <linearGradient id={`sw-area-grad-${sIdx()}`} x1="0" y1="0" x2="0" y2="1">
                          <stop offset="0%" stop-color={color()} stop-opacity="0.32" />
                          <stop offset="100%" stop-color={color()} stop-opacity="0.03" />
                        </linearGradient>
                      );
                    }}
                  </For>
                </defs>

                <For each={visibleSeries()}>
                  {(series, sIdx) => {
                    const color = () => resolveChartColor(series.color, sIdx());
                    const pts = () =>
                      series.data.map((d, i) => {
                        let yVal = safeNumber(d.y, 0);
                        if (props.mode === 'stacked') {
                          for (let prev = 0; prev < sIdx(); prev++) {
                            yVal += Math.max(0, safeNumber(visibleSeries()[prev]?.data[i]?.y, 0));
                          }
                        }
                        return { x: xAt(i, series.data.length), y: layout.yScale(yVal) };
                      });

                    return (
                      <g>
                        <path
                          d={buildAreaPath(pts(), baselineY, props.smooth)}
                          fill={`url(#sw-area-grad-${sIdx()})`}
                        />
                        <path
                          d={buildPolylinePath(pts(), props.smooth)}
                          fill="none"
                          stroke={color()}
                          stroke-width={series.lineOptions?.strokeWidth ?? 2}
                        />
                        <For each={pts()}>
                          {(pt, pIdx) => (
                            <circle
                              cx={pt.x}
                              cy={pt.y}
                              r={hoveredIdx() === pIdx() ? 5 : 3}
                              fill="#ffffff"
                              stroke={color()}
                              stroke-width="2"
                              class="cursor-pointer"
                              onMouseEnter={() => setHoveredIdx(pIdx())}
                              onMouseLeave={() => setHoveredIdx(null)}
                            />
                          )}
                        </For>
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
            hoveredIdx() !== null && xLabels().length > 1
              ? (hoveredIdx()! / (xLabels().length - 1)) * width()
              : width() / 2
          }
          y={24}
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
