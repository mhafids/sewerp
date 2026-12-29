import { For, Show, createMemo, createSignal, mergeProps, untrack } from 'solid-js';
import { resolveChartColor } from './palette';
import { describeDonutSlice, formatChartNumber, safeNumber } from './utils/math';
import { useChartContainer } from './utils/useChartContainer';
import { ChartStateWrapper } from './ChartStateWrapper';
import { ChartHoverCard } from './ChartHoverCard';
import { Legends, type LegendsProps } from './Legends';
import type { BaseChartProps, CalloutRenderer, ChartCalloutData, ChartLegendItem, DonutChartData } from './types';

export interface DonutChartProps extends BaseChartProps<'root' | 'svg' | 'legend'> {
  data: DonutChartData;
  size?: number;
  innerRadius?: number;
  valueInsideDonut?: string | number;
  centerText?: string;
  showLabelsInDonut?: boolean;
  legendProps?: Partial<LegendsProps>;
  onRenderCalloutPerDataPoint?: CalloutRenderer<ChartCalloutData>;
}

export function DonutChart(rawProps: DonutChartProps) {
  const props = mergeProps({ size: 200, innerRadius: 56, culture: 'id-ID', showLabelsInDonut: false }, rawProps);
  const { setRef, width } = useChartContainer(
    () => props.width,
    untrack(() => props.size)
  );
  const [hoveredIdx, setHoveredIdx] = createSignal<number | null>(null);
  const [selectedLegends, setSelectedLegends] = createSignal<string[]>([]);

  const rawItems = () => props.data?.chartData ?? [];
  const isEmpty = () => rawItems().length === 0 || rawItems().every((d) => safeNumber(d.data, 0) <= 0);

  const activeItems = createMemo(() => {
    const sel = selectedLegends();
    const list = rawItems().filter((d) => safeNumber(d.data, 0) > 0);
    if (sel.length === 0) return list;
    return list.filter((d) => sel.includes(d.legend ?? ''));
  });

  const totalValue = createMemo(() => activeItems().reduce((sum, d) => sum + Math.max(0, safeNumber(d.data, 0)), 0));

  const slices = createMemo(() => {
    const total = Math.max(1e-6, totalValue());
    let currentAngle = 0;
    return activeItems().map((item, idx) => {
      const val = Math.max(0, safeNumber(item.data, 0));
      const sweep = (val / total) * 360;
      const startAngle = currentAngle;
      const endAngle = currentAngle + sweep;
      currentAngle = endAngle;
      return {
        item,
        idx,
        val,
        pct: Math.round((val / total) * 100),
        startAngle,
        endAngle,
        color: resolveChartColor(item.color, idx),
      };
    });
  });

  const legends = createMemo<ChartLegendItem[]>(() =>
    rawItems().map((d, idx) => ({
      title: d.legend ?? `Item ${idx + 1}`,
      color: resolveChartColor(d.color, idx),
      shape: 'circle',
    }))
  );

  const calloutData = createMemo<ChartCalloutData | null>(() => {
    const idx = hoveredIdx();
    if (idx === null) return null;
    const s = slices()[idx];
    if (!s) return null;
    return {
      xLabel: s.item.legend ?? '',
      items: [
        {
          legend: `${s.pct}%`,
          value: s.item.yAxisCalloutData ?? formatChartNumber(s.val, props.culture),
          color: s.color,
        },
      ],
    };
  });

  const centerDisplay = () => {
    if (props.valueInsideDonut !== undefined) {
      return typeof props.valueInsideDonut === 'number'
        ? formatChartNumber(props.valueInsideDonut, props.culture)
        : props.valueInsideDonut;
    }
    if (props.centerText !== undefined) return props.centerText;
    return formatChartNumber(totalValue(), props.culture);
  };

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
      <div ref={setRef} class="relative w-full min-w-0 flex flex-col items-center">
        {(() => {
          const s = () => Math.min(props.size, Math.max(150, width()));
          const cx = () => s() / 2;
          const cy = () => s() / 2;
          const outerR = () => s() / 2 - 10;
          const innerR = () => Math.min(props.innerRadius, outerR() - 12);

          return (
            <svg
              role="img"
              aria-label={props.data?.chartTitle ?? 'Grafik donat'}
              width={s()}
              height={s()}
              viewBox={`0 0 ${s()} ${s()}`}
              class="overflow-visible select-none"
            >
              <For each={slices()}>
                {(slice) => {
                  const isHovered = () => hoveredIdx() === slice.idx;
                  const rOuter = () => (isHovered() ? outerR() + 4 : outerR());
                  return (
                    <path
                      d={describeDonutSlice(cx(), cy(), rOuter(), innerR(), slice.startAngle, slice.endAngle)}
                      fill={slice.color}
                      stroke="#ffffff"
                      stroke-width="2"
                      class="cursor-pointer transition-all"
                      onMouseEnter={() => setHoveredIdx(slice.idx)}
                      onMouseLeave={() => setHoveredIdx(null)}
                      onClick={() => slice.item.onClick?.()}
                    />
                  );
                }}
              </For>

              <text
                x={cx()}
                y={cy() + 5}
                text-anchor="middle"
                class="fill-[#131B14] text-base font-bold font-mono tabular-nums"
              >
                {centerDisplay()}
              </text>
            </svg>
          );
        })()}

        <ChartHoverCard
          visible={hoveredIdx() !== null}
          x={width() / 2}
          y={16}
          containerWidth={width()}
          data={calloutData()}
          renderCustom={props.onRenderCalloutPerDataPoint}
        />

        <Show when={!props.hideLegend}>
          <Legends
            legends={legends()}
            selectedLegends={selectedLegends()}
            canSelectMultipleLegends
            centerLegends
            onChange={setSelectedLegends}
            {...props.legendProps}
          />
        </Show>
      </div>
    </ChartStateWrapper>
  );
}
