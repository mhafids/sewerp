/* eslint-disable solid/no-innerhtml -- SVG markup comes from trusted bundled @fluentui/svg-icons assets. */
export type FluentIconProps = {
  /** SVG mentah dari @fluentui/svg-icons. */
  svg: string;
  size?: 12 | 16 | 20 | 24;
  class?: string;
  label?: string;
};

/**
 * Pembungkus tunggal untuk Fluent UI System Icons.
 * Ukuran default mengikuti class (w-4/h-4, w-5/h-5, dst).
 * Jika `size` diberikan, ukuran eksplisit menang atas class.
 */
export function FluentIcon(props: FluentIconProps) {
  return (
    <span
      class={`fluent-icon ${props.class ?? ''}`}
      role={props.label ? 'img' : undefined}
      aria-label={props.label}
      aria-hidden={props.label ? undefined : 'true'}
      style={props.size ? { width: `${props.size}px`, height: `${props.size}px` } : undefined}
      innerHTML={props.svg}
    />
  );
}
