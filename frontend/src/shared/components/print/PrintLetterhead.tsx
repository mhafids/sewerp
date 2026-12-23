import { Show } from 'solid-js';
import { useSiteSettings } from '@/shared/contexts/SiteSettingsContext';

export interface PrintLetterheadProps {
  /** Tampilkan logo square di mode thermal, wide di A4/A5. Default: true. */
  showLogo?: boolean;
  class?: string;
}

/**
 * Kop dokumen cetak yang mengambil identitas perusahaan dari Pengaturan Website.
 * A4/A5 memakai logo wide, thermal/label memakai logo square, dan bila logo
 * tidak tersedia kop jatuh ke teks nama perusahaan.
 */
export function PrintLetterhead(props: PrintLetterheadProps) {
  const site = useSiteSettings();
  const settings = () => site.settings();
  const addressLine = () => {
    const s = settings();
    return [s.address_street, s.address_city, s.address_province, s.address_postal_code]
      .map((part) => part.trim())
      .filter(Boolean)
      .join(', ');
  };
  const contactLine = () => {
    const s = settings();
    const parts: string[] = [];
    if (s.phone.trim()) parts.push(`Telp: ${s.phone.trim()}`);
    if (s.whatsapp.trim()) parts.push(`WA: ${s.whatsapp.trim()}`);
    if (s.email.trim()) parts.push(s.email.trim());
    if (s.website.trim()) parts.push(s.website.trim());
    return parts.join(' • ');
  };

  return (
    <div
      class={
        props.class ??
        'flex items-start justify-between gap-4 border-b border-slate-300 pb-3 mb-4 thermal:pb-2 thermal:mb-2'
      }
    >
      <div class="flex flex-col sm:flex-row print:flex-row thermal:flex-row items-start gap-2 sm:gap-3 min-w-0 thermal:gap-2">
        <Show when={props.showLogo !== false && site.squareLogoUrl()}>
          <img
            src={site.squareLogoUrl()}
            alt=""
            class="hidden thermal:block print-logo-square object-contain shrink-0"
          />
        </Show>
        <Show when={props.showLogo !== false && site.wideLogoUrl()}>
          <img
            src={site.wideLogoUrl()}
            alt=""
            class="thermal:hidden print-logo-wide object-contain shrink-0"
          />
        </Show>
        <div class="min-w-0 w-full break-words">
          <div class="font-bold text-base sm:text-lg print:text-lg leading-tight thermal:text-xs">{site.companyName()}</div>
          <Show when={settings().legal_name.trim()}>
            <div class="text-[11px] text-slate-500 thermal:text-[8px]">
              {settings().legal_name}
            </div>
          </Show>
          <Show when={addressLine()}>
            <div class="text-[11px] text-slate-600 thermal:text-[8px]">{addressLine()}</div>
          </Show>
          <Show when={contactLine()}>
            <div class="text-[11px] text-slate-600 thermal:text-[8px]">{contactLine()}</div>
          </Show>
          <Show when={settings().tax_id.trim()}>
            <div class="text-[10px] text-slate-500 thermal:text-[8px]">
              NPWP: {settings().tax_id}
            </div>
          </Show>
        </div>
      </div>
    </div>
  );
}

/** Catatan kaki dokumen dari Pengaturan Website; tidak merender apa pun bila kosong. */
export function PrintFooterNote(props: { class?: string }) {
  const site = useSiteSettings();
  return (
    <Show when={site.settings().document_footer_note.trim()}>
      <div
        class={
          props.class ??
          'mt-4 pt-2 border-t border-slate-200 text-[10px] text-slate-500 thermal:text-[8px] thermal:mt-2 thermal:pt-1'
        }
      >
        {site.settings().document_footer_note.trim()}
      </div>
    </Show>
  );
}
