/* eslint-disable solid/no-innerhtml -- SVG is generated locally by the qrcode encoder, not raw user HTML. */
import { createResource } from 'solid-js';
import QRCode from 'qrcode';

interface QrCodeSvgProps {
  value: string;
  /** Ukuran kotak QR dalam px */
  size?: number;
  class?: string;
}

/**
 * QR code asli (bisa discan) via library `qrcode`,
 * dirender sebagai SVG inline sehingga tajam saat dicetak.
 */
export function QrCodeSvg(props: QrCodeSvgProps) {
  const size = () => props.size ?? 96;

  const [svg] = createResource(
    () => props.value,
    (value) =>
      QRCode.toString(value, {
        type: 'svg',
        margin: 0,
        errorCorrectionLevel: 'M',
      })
  );

  return (
    <div
      class={`inline-block overflow-hidden ${props.class ?? ''}`}
      style={{ width: `${size()}px`, height: `${size()}px` }}
      innerHTML={svg() ?? ''}
    />
  );
}
