interface BarcodeSvgProps {
  value: string;
  width?: number;
  height?: number;
  class?: string;
}

// Generate visual code 128 / pseudo-barcode SVG stripes from string
export function BarcodeSvg(props: BarcodeSvgProps) {
  const width = props.width || 180;
  const height = props.height || 40;

  // Generate deterministic bar widths from characters
  const generateBars = () => {
    const bars: Array<{ x: number; w: number }> = [];
    let currentX = 5;
    const str = props.value.toUpperCase();

    for (let i = 0; i < str.length; i++) {
      const code = str.charCodeAt(i);
      const b1 = (code % 3) + 1;
      const b2 = ((code >> 1) % 2) + 1;
      const b3 = ((code >> 2) % 3) + 1;

      bars.push({ x: currentX, w: b1 });
      currentX += b1 + 2;
      bars.push({ x: currentX, w: b2 });
      currentX += b2 + 1;
      bars.push({ x: currentX, w: b3 });
      currentX += b3 + 2;
    }
    return bars;
  };

  return (
    <div class={`inline-flex flex-col items-center ${props.class || ''}`}>
      <svg
        width={width}
        height={height}
        viewBox={`0 0 ${width} ${height}`}
        class="overflow-visible"
      >
        <rect width={width} height={height} fill="white" />
        {generateBars().map((b) => (
          <rect x={b.x} y="2" width={b.w} height={height - 4} fill="black" />
        ))}
      </svg>
      <span class="text-[10px] font-mono tracking-widest text-slate-800 font-bold mt-0.5">
        *{props.value}*
      </span>
    </div>
  );
}
