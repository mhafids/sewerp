import { For, Show, createMemo, createSignal, mergeProps } from 'solid-js';
import { resolveChartColor } from './palette';
import { buildPolylinePath, formatChartNumber, safeNumber } from './utils/math';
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

export interface LineChartProps extends BaseChartProps<'root' | 'svg' | 'legend'> {
  data: LineChartData;
  yMinValue?: number;
  yMaxValue?: number;
  yAxisTickFormat?: (val: number) => string;
  smooth?: boolean;
  showPoints?: boolean;
  legendProps?: Partial<LegendsProps>;
  onRenderCalloutPerDataPoint?: CalloutRenderer<ChartCalloutData>;
}

export function LineChart(rawProps: LineChartProps) {
  const props = mergeProps({ height: 260, smooth: false, showPoints: true, culture: 'id-ID' }, rawProps);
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
    let minY = Infinity;
    let maxY = -Infinity;
    for (const s of visibleSeries()) {
      for (const pt of s.data) {
        const y = safeNumber(pt.y, 0);
        if (y < minY) minY = y;
        if (y > maxY) maxY = y;
      }
    }
    if (!Number.isFinite(minY)) return { min: 0, max: 10 };
    return { min: minY, max: maxY };
  });

  const legends = createMemo<ChartLegendItem[]>(() =>
    seriesList().map((s, idx) => ({
      title: s.legend,
      color: resolveChartColor(s.color, idx),
      shape: 'line',
    }))
  );

  const calloutData = createMemo<ChartCalloutData | null>(() => {
    const idx = hoveredIdx();
    if (idx === null) return null;
    const labels = xLabels();
    return {
      xLabel: labels[idx] ?? '',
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
          ariaLabel={props.data?.chartTitle ?? 'Grafik garis'}
        >
          {(layout) => {
            const xAt = (idx: number, total: number) =>
              total <= 1
                ? layout.margins.left + layout.plotWidth / 2
                : layout.margins.left + (idx / (total - 1)) * layout.plotWidth;

            return (
              <g>
                <For each={visibleSeries()}>
                  {(series, sIdx) => {
                    const color = () => resolveChartColor(series.color, sIdx());
                    const pts = () =>
                      series.data.map((d, i) => ({
                        x: xAt(i, series.data.length),
                        y: layout.yScale(safeNumber(d.y, 0)),
                      }));
                    return (
                      <g opacity={series.opacity ?? 1}>
                        <path
                          d={buildPolylinePath(pts(), props.smooth)}
                          fill="none"
                          stroke={color()}
                          stroke-width={series.lineOptions?.strokeWidth ?? 2.5}
                          stroke-dasharray={series.lineOptions?.strokeDasharray}
                          stroke-linecap="round"
                          stroke-linejoin="round"
                        />
                        <Show when={props.showPoints}>
                          <For each={pts()}>
                            {(pt, pIdx) => (
                              <circle
                                cx={pt.x}
                                cy={pt.y}
                                r={hoveredIdx() === pIdx() ? 5 : 3.5}
                                fill="#ffffff"
                                stroke={color()}
                                stroke-width="2"
                                class="cursor-pointer transition-all"
                                onMouseEnter={() => setHoveredIdx(pIdx())}
                                onMouseLeave={() => setHoveredIdx(null)}
                                onClick={() => series.data[pIdx()]?.onDataPointClick?.()}
                              />
                            )}
                          </For>
                        </Show>
                      </g>
                    );
                  }}
                </For>

                {/* Hover Crosshair */}
                <Show when={hoveredIdx() !== null && xLabels().length > 0}>
                  <line
                    x1={xAt(hoveredIdx()!, xLabels().length)}
                    x2={xAt(hoveredIdx()!, xLabels().length)}
                    y1={layout.margins.top}
                    y2={layout.margins.top + layout.plotHeight}
                    stroke="#9FC890"
                    stroke-width="1"
                    stroke-dasharray="3 3"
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
