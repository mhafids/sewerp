export interface Point2D {
  x: number;
  y: number;
}

export function clamp(value: number, min: number, max: number): number {
  if (!Number.isFinite(value)) return min;
  return Math.min(Math.max(value, min), max);
}

export function safeNumber(value: unknown, fallback = 0): number {
  return typeof value === 'number' && Number.isFinite(value) ? value : fallback;
}

export function formatChartNumber(value: number, culture = 'id-ID', compact = false): string {
  const n = safeNumber(value, 0);
  try {
    return new Intl.NumberFormat(
      culture,
      compact ? { notation: 'compact', maximumFractionDigits: 1 } : undefined
    ).format(n);
  } catch {
    return String(n);
  }
}

function niceStep(range: number, targetTicks: number): number {
  const roughStep = range / Math.max(1, targetTicks - 1);
  const exponent = Math.floor(Math.log10(roughStep));
  const fraction = roughStep / 10 ** exponent;
  let niceFraction: number;
  if (fraction <= 1) niceFraction = 1;
  else if (fraction <= 2) niceFraction = 2;
  else if (fraction <= 5) niceFraction = 5;
  else niceFraction = 10;
  return niceFraction * 10 ** exponent;
}

export function computeNiceTicks(
  rawMin: number,
  rawMax: number,
  targetCount = 5
): { min: number; max: number; ticks: number[] } {
  const minVal = safeNumber(rawMin, 0);
  const maxVal = safeNumber(rawMax, 0);

  if (minVal === maxVal) {
    const pad = minVal === 0 ? 10 : Math.abs(minVal) * 0.2;
    const lo = minVal >= 0 ? 0 : minVal - pad;
    const hi = minVal >= 0 ? (minVal === 0 ? 10 : minVal + pad) : 0;
    return computeNiceTicks(lo, hi, targetCount);
  }

  const lo = Math.min(minVal, maxVal);
  const hi = Math.max(minVal, maxVal);
  const step = niceStep(hi - lo, targetCount);
  const niceMin = Math.floor(lo / step) * step;
  const niceMax = Math.ceil(hi / step) * step;

  const ticks: number[] = [];
  const maxIterations = 24;
  for (let i = 0; i <= maxIterations; i++) {
    const val = Number((niceMin + i * step).toPrecision(12));
    ticks.push(val);
    if (val >= niceMax - step * 1e-9) break;
  }

  return { min: niceMin, max: niceMax, ticks };
}

export function linearScale(domain: [number, number], range: [number, number]): (value: number) => number {
  const d0 = safeNumber(domain[0], 0);
  const d1 = safeNumber(domain[1], 1);
  const r0 = safeNumber(range[0], 0);
  const r1 = safeNumber(range[1], 0);
  const span = d1 - d0;

  return (value: number) => {
    const v = safeNumber(value, d0);
    if (span === 0) return (r0 + r1) / 2;
    return r0 + ((v - d0) / span) * (r1 - r0);
  };
}

export function bandScale(
  count: number,
  range: [number, number],
  paddingInner = 0.28,
  paddingOuter = 0.14
): { step: number; bandwidth: number; position: (index: number) => number } {
  const r0 = safeNumber(range[0], 0);
  const r1 = safeNumber(range[1], 0);
  const totalWidth = Math.max(0, r1 - r0);
  const n = Math.max(1, count);
  const denom = Math.max(1e-6, n - paddingInner + 2 * paddingOuter);
  const step = totalWidth / denom;
  const bandwidth = Math.max(1, step * (1 - paddingInner));
  const offset = step * paddingOuter;

  return {
    step,
    bandwidth,
    position: (index: number) => r0 + offset + clamp(index, 0, n - 1) * step,
  };
}

export function buildPolylinePath(points: Point2D[], smooth = false): string {
  if (points.length === 0) return '';
  const firstPoint = points[0];
  if (!firstPoint) return '';
  if (points.length === 1) return `M ${firstPoint.x} ${firstPoint.y}`;
  if (!smooth || points.length === 2) {
    return points.map((p, i) => `${i === 0 ? 'M' : 'L'} ${p.x.toFixed(2)} ${p.y.toFixed(2)}`).join(' ');
  }

  let d = `M ${firstPoint.x.toFixed(2)} ${firstPoint.y.toFixed(2)}`;
  for (let i = 0; i < points.length - 1; i++) {
    const p0 = points[Math.max(0, i - 1)];
    const p1 = points[i];
    const p2 = points[i + 1];
    const p3 = points[Math.min(points.length - 1, i + 2)];
    if (!p0 || !p1 || !p2 || !p3) continue;

    const cp1x = p1.x + (p2.x - p0.x) / 6;
    const cp1y = p1.y + (p2.y - p0.y) / 6;
    const cp2x = p2.x - (p3.x - p1.x) / 6;
    const cp2y = p2.y - (p3.y - p1.y) / 6;

    d += ` C ${cp1x.toFixed(2)} ${cp1y.toFixed(2)}, ${cp2x.toFixed(2)} ${cp2y.toFixed(2)}, ${p2.x.toFixed(2)} ${p2.y.toFixed(2)}`;
  }
  return d;
}

export function buildAreaPath(points: Point2D[], baselineY: number, smooth = false): string {
  if (points.length === 0) return '';
  const line = buildPolylinePath(points, smooth);
  const last = points[points.length - 1];
  const first = points[0];
  if (!last || !first) return '';
  return `${line} L ${last.x.toFixed(2)} ${baselineY.toFixed(2)} L ${first.x.toFixed(2)} ${baselineY.toFixed(2)} Z`;
}

function polarToCartesian(cx: number, cy: number, radius: number, angleDeg: number): Point2D {
  const rad = ((angleDeg - 90) * Math.PI) / 180;
  return {
    x: cx + radius * Math.cos(rad),
    y: cy + radius * Math.sin(rad),
  };
}

export function describeArc(
  cx: number,
  cy: number,
  radius: number,
  startAngleDeg: number,
  endAngleDeg: number
): string {
  const span = Math.abs(endAngleDeg - startAngleDeg);
  if (span >= 359.99) {
    const mid = startAngleDeg + 180;
    return `${describeArc(cx, cy, radius, startAngleDeg, mid)} ${describeArc(cx, cy, radius, mid, endAngleDeg)}`;
  }
  const start = polarToCartesian(cx, cy, radius, endAngleDeg);
  const end = polarToCartesian(cx, cy, radius, startAngleDeg);
  const largeArc = endAngleDeg - startAngleDeg <= 180 ? '0' : '1';
  return `M ${start.x.toFixed(2)} ${start.y.toFixed(2)} A ${radius.toFixed(2)} ${radius.toFixed(2)} 0 ${largeArc} 0 ${end.x.toFixed(2)} ${end.y.toFixed(2)}`;
}

export function describeDonutSlice(
  cx: number,
  cy: number,
  outerR: number,
  innerR: number,
  startAngleDeg: number,
  endAngleDeg: number
): string {
  const span = endAngleDeg - startAngleDeg;
  if (span >= 359.99) {
    const mid = startAngleDeg + 180;
    return `${describeDonutSlice(cx, cy, outerR, innerR, startAngleDeg, mid)} ${describeDonutSlice(cx, cy, outerR, innerR, mid, endAngleDeg)}`;
  }

  const outerStart = polarToCartesian(cx, cy, outerR, startAngleDeg);
  const outerEnd = polarToCartesian(cx, cy, outerR, endAngleDeg);
  const largeArc = span <= 180 ? '0' : '1';

  if (innerR <= 0) {
    return [
      `M ${cx.toFixed(2)} ${cy.toFixed(2)}`,
      `L ${outerStart.x.toFixed(2)} ${outerStart.y.toFixed(2)}`,
      `A ${outerR.toFixed(2)} ${outerR.toFixed(2)} 0 ${largeArc} 1 ${outerEnd.x.toFixed(2)} ${outerEnd.y.toFixed(2)}`,
      'Z',
    ].join(' ');
  }

  const innerEnd = polarToCartesian(cx, cy, innerR, endAngleDeg);
  const innerStart = polarToCartesian(cx, cy, innerR, startAngleDeg);

  return [
    `M ${outerStart.x.toFixed(2)} ${outerStart.y.toFixed(2)}`,
    `A ${outerR.toFixed(2)} ${outerR.toFixed(2)} 0 ${largeArc} 1 ${outerEnd.x.toFixed(2)} ${outerEnd.y.toFixed(2)}`,
    `L ${innerEnd.x.toFixed(2)} ${innerEnd.y.toFixed(2)}`,
    `A ${innerR.toFixed(2)} ${innerR.toFixed(2)} 0 ${largeArc} 0 ${innerStart.x.toFixed(2)} ${innerStart.y.toFixed(2)}`,
    'Z',
  ].join(' ');
}
