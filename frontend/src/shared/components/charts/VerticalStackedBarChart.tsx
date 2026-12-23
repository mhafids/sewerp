import { For, Show, createMemo, createSignal, mergeProps } from 'solid-js';
import { resolveChartColor } from './palette';
import { bandScale, buildPolylinePath, formatChartNumber, safeNumber } from './utils/math';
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
  VerticalStackedBarDataPoint,
} from './types';

export interface VerticalStackedBarChartProps extends BaseChartProps<'root' | 'svg' | 'legend'> {
  data: VerticalStackedBarDataPoint[];
  chartTitle?: string;
  barWidth?: number;
  yMaxValue?: number;
  yAxisTickFormat?: (val: number) => string;
  legendProps?: Partial<LegendsProps>;
  onRenderCalloutPerDataPoint?: CalloutRenderer<ChartCalloutData>;
}

export function VerticalStackedBarChart(rawProps: VerticalStackedBarChartProps) {
  const props = mergeProps({ height: 260, culture: 'id-ID' }, rawProps);
  const { setRef, width } = useChartContainer(() => props.width);
  const [selectedLegends, setSelectedLegends] = createSignal<string[]>([]);
  const [hoveredIdx, setHoveredIdx] = createSignal<number | null>(null);

  const points = () => props.data ?? [];
  const isEmpty = () => points().length === 0;

  const legends = createMemo<ChartLegendItem[]>(() => {
    const map = new Map<string, ChartLegendItem>();
    let idx = 0;
    for (const p of points()) {
      for (const item of p.chartData) {
        if (!map.has(item.legend)) {
          map.set(item.legend, {
            title: item.legend,
            color: resolveChartColor(item.color, idx++),
            shape: 'rect',
          });
        }
      }
      if (p.lineData?.legend && !map.has(p.lineData.legend)) {
        map.set(p.lineData.legend, {
          title: p.lineData.legend,
          color: p.lineData.color ?? '#131B14',
          shape: 'line',
        });
      }
    }
    return Array.from(map.values());
  });

  const maxY = createMemo(() => {
    const sel = selectedLegends();
    let m = 0;
    for (const p of points()) {
      let stackSum = 0;
      for (const item of p.chartData) {
        if (sel.length > 0 && !sel.includes(item.legend)) continue;
        stackSum += Math.max(0, safeNumber(item.data, 0));
      }
      const lineY = p.lineData ? safeNumber(p.lineData.y, 0) : 0;
      m = Math.max(m, stackSum, lineY);
    }
    return m;
  });

  const calloutData = createMemo<ChartCalloutData | null>(() => {
    const idx = hoveredIdx();
    if (idx === null) return null;
    const p = points()[idx];
    if (!p) return null;
    const sel = selectedLegends();
    const items = p.chartData
      .filter((item) => sel.length === 0 || sel.includes(item.legend))
      .map((item, sIdx) => ({
        legend: item.legend,
        value: item.yAxisCalloutData ?? formatChartNumber(item.data, props.culture),
        color: resolveChartColor(item.color, sIdx),
      }));
    if (p.lineData) {
      items.push({
        legend: p.lineData.legend ?? 'Target',
        value: formatChartNumber(p.lineData.y, props.culture),
        color: p.lineData.color ?? '#131B14',
      });
    }
    return {
      xLabel: String(p.xAxisPoint),
      items,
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
          yMinValue={0}
          yMaxValue={props.yMaxValue}
          dataMinY={0}
          dataMaxY={maxY()}
          xLabels={points().map((p) => String(p.xAxisPoint))}
          culture={props.culture}
          yAxisTickFormat={props.yAxisTickFormat}
          ariaLabel={props.chartTitle ?? 'Grafik batang bertumpuk'}
        >
          {(layout) => {
            const band = bandScale(points().length, [
              layout.margins.left,
              layout.margins.left + layout.plotWidth,
            ]);
            const bw = () =>
              props.barWidth ? Math.min(props.barWidth, band.bandwidth) : Math.min(36, band.bandwidth);
            const sel = () => selectedLegends();

            const linePoints = createMemo(() =>
              points()
                .map((p, idx) =>
                  p.lineData
                    ? {
                        x: band.position(idx) + band.bandwidth / 2,
                        y: layout.yScale(safeNumber(p.lineData.y, 0)),
                      }
                    : null
                )
                .filter((x): x is NonNullable<typeof x> => x !== null)
            );

            return (
              <g>
                <For each={points()}>
                  {(point, pIdx) => {
                    const xPos = () => band.position(pIdx()) + (band.bandwidth - bw()) / 2;
                    const activeItems = () =>
                      point.chartData.filter((i) => sel().length === 0 || sel().includes(i.legend));

                    const segments = createMemo(() => {
                      let acc = 0;
                      return activeItems().map((item, sIdx) => {
                        const val = Math.max(0, safeNumber(item.data, 0));
                        const yBottom = layout.yScale(acc);
                        acc += val;
                        const yTop = layout.yScale(acc);
                        return {
                          y: yTop,
                          height: Math.max(0, yBottom - yTop),
                          color: resolveChartColor(item.color, sIdx),
                        };
                      });
                    });

                    return (
                      <g
                        onMouseEnter={() => setHoveredIdx(pIdx())}
                        onMouseLeave={() => setHoveredIdx(null)}
                      >
                        <For each={segments()}>
                          {(seg) => (
                            <rect
                              x={xPos()}
                              y={seg.y}
                              width={bw()}
                              height={seg.height}
                              fill={seg.color}
                              opacity={hoveredIdx() === null || hoveredIdx() === pIdx() ? 1 : 0.65}
                              class="cursor-pointer transition-opacity"
                            />
                          )}
                        </For>
                      </g>
                    );
                  }}
                </For>

                <Show when={linePoints().length > 1}>
                  <path
                    d={buildPolylinePath(linePoints(), false)}
                    fill="none"
                    stroke="#131B14"
                    stroke-width="2"
                    stroke-dasharray="4 3"
                    pointer-events="none"
                  />
                </Show>
              </g>
            );
          }}
        </CartesianChartFrame>

        <ChartHoverCard
          visible={hoveredIdx() !== null}
          x={
            hoveredIdx() !== null
              ? ((hoveredIdx()! + 0.5) / Math.max(1, points().length)) * width()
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
