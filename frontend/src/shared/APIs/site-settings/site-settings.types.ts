export type SiteLogoVariant = 'square' | 'wide';

export interface SiteBankAccount {
  id: string;
  bank_name: string;
  account_number: string;
  account_holder: string;
  sort_order: number;
  is_active: boolean;
}

export interface SiteLogoInfo {
  variant: SiteLogoVariant;
  url: string;
  file_name: string;
  mime_type: string;
  size_bytes: number;
  width?: number;
  height?: number;
  updated_at: string;
}

export interface SiteSettings {
  company_name: string;
  legal_name: string;
  tax_id: string;
  phone: string;
  whatsapp: string;
  email: string;
  website: string;
  address_street: string;
  address_city: string;
  address_province: string;
  address_postal_code: string;
  document_footer_note: string;
  signer_name: string;
  signer_title: string;
  bank_accounts: SiteBankAccount[];
  logos: Partial<Record<SiteLogoVariant, SiteLogoInfo>>;
  updated_at: string;
}

export interface UpdateSiteBankAccountInput {
  id?: string;
  bank_name: string;
  account_number: string;
  account_holder: string;
  is_active: boolean;
}

export interface UpdateSiteSettingsInput {
  company_name: string;
  legal_name: string;
  tax_id: string;
  phone: string;
  whatsapp: string;
  email: string;
  website: string;
  address_street: string;
  address_city: string;
  address_province: string;
  address_postal_code: string;
  document_footer_note: string;
  signer_name: string;
  signer_title: string;
  bank_accounts: UpdateSiteBankAccountInput[];
}
