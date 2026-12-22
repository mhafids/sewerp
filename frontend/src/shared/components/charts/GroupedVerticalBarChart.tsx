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
  GroupedVerticalBarDataPoint,
} from './types';

export interface GroupedVerticalBarChartProps extends BaseChartProps<'root' | 'svg' | 'legend'> {
  data: GroupedVerticalBarDataPoint[];
  chartTitle?: string;
  barWidth?: number;
  yMaxValue?: number;
  yAxisTickFormat?: (val: number) => string;
  legendProps?: Partial<LegendsProps>;
  onRenderCalloutPerDataPoint?: CalloutRenderer<ChartCalloutData>;
}

export function GroupedVerticalBarChart(rawProps: GroupedVerticalBarChartProps) {
  const props = mergeProps({ height: 260, culture: 'id-ID' }, rawProps);
  const { setRef, width } = useChartContainer(() => props.width);
  const [selectedLegends, setSelectedLegends] = createSignal<string[]>([]);
  const [hoveredGroupIdx, setHoveredGroupIdx] = createSignal<number | null>(null);

  const groups = () => props.data ?? [];
  const isEmpty = () => groups().length === 0;

  const legends = createMemo<ChartLegendItem[]>(() => {
    const map = new Map<string, ChartLegendItem>();
    let idx = 0;
    for (const g of groups()) {
      for (const s of g.series) {
        if (!map.has(s.legend)) {
          map.set(s.legend, {
            title: s.legend,
            color: resolveChartColor(s.color, idx++),
            shape: 'rect',
          });
        }
      }
    }
    return Array.from(map.values());
  });

  const maxY = createMemo(() => {
    const sel = selectedLegends();
    let m = 0;
    for (const g of groups()) {
      for (const s of g.series) {
        if (sel.length > 0 && !sel.includes(s.legend)) continue;
        const val = safeNumber(s.data, 0);
        if (val > m) m = val;
      }
    }
    return m;
  });

  const calloutData = createMemo<ChartCalloutData | null>(() => {
    const idx = hoveredGroupIdx();
    if (idx === null) return null;
    const g = groups()[idx];
    if (!g) return null;
    const sel = selectedLegends();
    return {
      xLabel: g.name,
      items: g.series
        .filter((s) => sel.length === 0 || sel.includes(s.legend))
        .map((s, sIdx) => ({
          legend: s.legend,
          value: s.yAxisCalloutData ?? formatChartNumber(s.data, props.culture),
          color: resolveChartColor(s.color, sIdx),
        })),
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
          xLabels={groups().map((g) => g.name)}
          culture={props.culture}
          yAxisTickFormat={props.yAxisTickFormat}
          ariaLabel={props.chartTitle ?? 'Grafik batang berkelompok'}
        >
          {(layout) => {
            const groupBand = bandScale(groups().length, [
              layout.margins.left,
              layout.margins.left + layout.plotWidth,
            ]);
            const baselineY = layout.margins.top + layout.plotHeight;
            const sel = () => selectedLegends();

            return (
              <g>
                <For each={groups()}>
                  {(group, gIdx) => {
                    const activeSeries = () =>
                      group.series.filter((s) => sel().length === 0 || sel().includes(s.legend));
                    const subBand = () =>
                      bandScale(
                        Math.max(1, activeSeries().length),
                        [groupBand.position(gIdx()), groupBand.position(gIdx()) + groupBand.bandwidth],
                        0.15,
                        0.05
                      );
                    const bw = () =>
                      props.barWidth
                        ? Math.min(props.barWidth, subBand().bandwidth)
                        : Math.min(24, subBand().bandwidth);

                    return (
                      <g
                        onMouseEnter={() => setHoveredGroupIdx(gIdx())}
                        onMouseLeave={() => setHoveredGroupIdx(null)}
                      >
                        <For each={activeSeries()}>
                          {(s, sIdx) => {
                            const barTop = () => layout.yScale(safeNumber(s.data, 0));
                            const barH = () => Math.max(0, baselineY - barTop());
                            const xPos = () => subBand().position(sIdx()) + (subBand().bandwidth - bw()) / 2;
                            return (
                              <rect
                                x={xPos()}
                                y={barTop()}
                                width={bw()}
                                height={barH()}
                                rx="4"
                                ry="4"
                                fill={resolveChartColor(s.color, sIdx())}
                                opacity={hoveredGroupIdx() === null || hoveredGroupIdx() === gIdx() ? 1 : 0.65}
                                class="cursor-pointer transition-opacity"
                              />
                            );
                          }}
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
          visible={hoveredGroupIdx() !== null}
          x={
            hoveredGroupIdx() !== null
              ? ((hoveredGroupIdx()! + 0.5) / Math.max(1, groups().length)) * width()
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
