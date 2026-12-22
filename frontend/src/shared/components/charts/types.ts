import type { JSX } from 'solid-js';

export interface ChartMargins {
  top?: number;
  right?: number;
  bottom?: number;
  left?: number;
}

export interface ChartLegendItem {
  title: string;
  color: string;
  action?: () => void;
  hoverAction?: () => void;
  onMouseOutAction?: () => void;
  shape?: 'rect' | 'circle' | 'line';
  disabled?: boolean;
  data?: unknown;
}

export interface ChartCalloutItem {
  legend: string;
  value: string | number;
  color?: string;
}

export interface ChartCalloutData {
  xLabel?: string;
  items: ChartCalloutItem[];
}

export interface BaseChartProps<Slots extends string = 'root'> {
  class?: string;
  classNames?: Partial<Record<Slots, string>>;
  unstyled?: boolean;
  variant?: 'card' | 'bare';
  loading?: boolean;
  error?: string | boolean;
  onRetry?: () => void;
  emptyTitle?: string;
  emptyDescription?: string;
  width?: number;
  height?: number;
  margins?: ChartMargins;
  culture?: string;
  hideLegend?: boolean;
}

export interface LineChartDataPoint {
  x: number | string | Date;
  y: number;
  xAxisCalloutData?: string;
  yAxisCalloutData?: string;
  onDataPointClick?: () => void;
}

export interface LineChartSeries {
  legend: string;
  data: LineChartDataPoint[];
  color?: string;
  opacity?: number;
  lineOptions?: {
    strokeWidth?: number;
    strokeDasharray?: string;
  };
}

export interface LineChartData {
  chartTitle?: string;
  lineChartData: LineChartSeries[];
}

export interface VerticalBarDataPoint {
  x: number | string;
  y: number;
  legend?: string;
  color?: string;
  xAxisCalloutData?: string;
  yAxisCalloutData?: string;
  onClick?: () => void;
}

export interface GroupedVerticalBarSeries {
  key: string;
  data: number;
  color?: string;
  legend: string;
  xAxisCalloutData?: string;
  yAxisCalloutData?: string;
}

export interface GroupedVerticalBarDataPoint {
  name: string;
  series: GroupedVerticalBarSeries[];
}

export interface VerticalStackedBarDataItem {
  legend: string;
  data: number;
  color?: string;
  xAxisCalloutData?: string;
  yAxisCalloutData?: string;
}

export interface VerticalStackedBarDataPoint {
  xAxisPoint: string | number;
  chartData: VerticalStackedBarDataItem[];
  lineData?: {
    y: number;
    color?: string;
    legend?: string;
  };
}

export interface HorizontalBarDataPoint {
  legend: string;
  horizontalBarChartdata: {
    x: number;
    y?: number;
  };
  color?: string;
  xAxisCalloutData?: string;
  yAxisCalloutData?: string;
  onClick?: () => void;
}

export interface HorizontalBarChartData {
  chartTitle?: string;
  chartData: HorizontalBarDataPoint[];
}

export interface HorizontalBarWithAxisDataPoint {
  x: number;
  y: string | number;
  legend?: string;
  color?: string;
  xAxisCalloutData?: string;
  yAxisCalloutData?: string;
  onClick?: () => void;
}

export interface DonutChartDataPoint {
  legend?: string;
  data?: number;
  color?: string;
  xAxisCalloutData?: string;
  yAxisCalloutData?: string;
  onClick?: () => void;
}

export interface DonutChartData {
  chartTitle?: string;
  chartData?: DonutChartDataPoint[];
}

export interface GaugeSegment {
  legend: string;
  size: number;
  color?: string;
}

export interface SparklineDataPoint {
  x: number | string | Date;
  y: number;
}

export type CalloutRenderer<T = ChartCalloutData> = (data: T) => JSX.Element;
