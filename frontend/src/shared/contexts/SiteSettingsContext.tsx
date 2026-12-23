import {
  createContext,
  createEffect,
  createMemo,
  useContext,
  type JSX,
} from 'solid-js';
import { createPublicSiteSettingsQuery, type SiteLogoVariant, type SiteSettings } from '@/shared/APIs';
import { COMPANY_PROFILE } from '@/shared/constants/company';

const FALLBACK_SETTINGS: SiteSettings = {
  company_name: COMPANY_PROFILE.name,
  legal_name: '',
  tax_id: '',
  phone: COMPANY_PROFILE.phone,
  whatsapp: '',
  email: '',
  website: '',
  address_street: COMPANY_PROFILE.street,
  address_city: COMPANY_PROFILE.city,
  address_province: COMPANY_PROFILE.province,
  address_postal_code: COMPANY_PROFILE.postal_code,
  document_footer_note: '',
  signer_name: '',
  signer_title: '',
  bank_accounts: [],
  logos: {},
  updated_at: '',
};

export interface SiteSettingsContextValue {
  settings: () => SiteSettings;
  companyName: () => string;
  logoUrl: (variant: SiteLogoVariant) => string | undefined;
  squareLogoUrl: () => string | undefined;
  wideLogoUrl: () => string | undefined;
  faviconUrl: () => string;
  faviconType: () => string;
  activeBankAccounts: () => SiteSettings['bank_accounts'];
  isLoading: () => boolean;
  refetch: () => Promise<unknown>;
}

const SiteSettingsContext = createContext<SiteSettingsContextValue>();

export function SiteSettingsProvider(props: { children: JSX.Element }) {
  const query = createPublicSiteSettingsQuery();

  const settings = createMemo<SiteSettings>(() => {
    const data = query.data;
    if (!data) return FALLBACK_SETTINGS;
    return {
      ...FALLBACK_SETTINGS,
      ...data,
      bank_accounts: data.bank_accounts ?? [],
      logos: data.logos ?? {},
    };
  });

  const companyName = () => settings().company_name.trim() || 'SewERP';

  const logoUrl = (variant: SiteLogoVariant) => settings().logos[variant]?.url;
  const squareLogoUrl = () => logoUrl('square') ?? logoUrl('wide');
  const wideLogoUrl = () => logoUrl('wide') ?? logoUrl('square');
  const faviconUrl = () => squareLogoUrl() ?? '/favicon.svg';
  const faviconType = () => {
    const logo = settings().logos.square ?? settings().logos.wide;
    return logo?.mime_type || 'image/svg+xml';
  };

  const activeBankAccounts = () =>
    [...settings().bank_accounts]
      .filter((acc) => acc.is_active)
      .sort((a, b) => a.sort_order - b.sort_order);

  createEffect(() => {
    if (typeof document === 'undefined') return;
    const name = companyName();
    document.title = `${name} — Sistem Operasional Pabrik Konveksi`;
    const appleTitle = document.querySelector('meta[name="apple-mobile-web-app-title"]');
    if (appleTitle) appleTitle.setAttribute('content', name);

    let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
    if (!link) {
      link = document.createElement('link');
      link.rel = 'icon';
      document.head.appendChild(link);
    }
    link.type = faviconType();
    link.href = faviconUrl();
  });

  const value: SiteSettingsContextValue = {
    settings,
    companyName,
    logoUrl,
    squareLogoUrl,
    wideLogoUrl,
    faviconUrl,
    faviconType,
    activeBankAccounts,
    isLoading: () => query.isPending,
    refetch: () => query.refetch(),
  };

  return (
    <SiteSettingsContext.Provider value={value}>
      {props.children}
    </SiteSettingsContext.Provider>
  );
}

export function useSiteSettings(): SiteSettingsContextValue {
  const ctx = useContext(SiteSettingsContext);
  if (!ctx) {
    throw new Error('useSiteSettings must be used inside SiteSettingsProvider');
  }
  return ctx;
}
