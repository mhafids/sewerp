import { at } from '@/shared/utils/at';

export const SEWERP_CHART_PALETTE = [
  '#3F6F34', // matcha-600 (Primary)
  '#D9537C', // sakura-500 (Secondary)
  '#0284C7', // domain.crm (Sky)
  '#D97706', // domain.production (Amber)
  '#7C3AED', // domain.qc (Violet)
  '#059669', // domain.billing (Emerald)
  '#0D9488', // domain.fulfillment (Teal)
  '#558B47', // matcha-500
] as const;

export function resolveChartColor(color?: string, index = 0): string {
  if (color && color.trim().length > 0) return color;
  return at(SEWERP_CHART_PALETTE, Math.abs(index) % SEWERP_CHART_PALETTE.length);
}
