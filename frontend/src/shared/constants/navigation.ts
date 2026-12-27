export type KnownSidebarIcon =
  | 'home'
  | 'package'
  | 'users'
  | 'factory'
  | 'credit-card'
  | 'clipboard-check'
  | 'truck'
  | 'bar-chart'
  | 'file-text'
  | 'palette'
  | 'shield'
  | 'settings'
  | 'user'
  | 'tags'
  | 'layers'
  | 'circle'
  | 'landmark'
  | 'wallet';

export type SidebarIconName = KnownSidebarIcon | (string & {});

export interface SidebarNavItemConfig {
  id: string;
  label: string;
  mobileLabel?: string;
  href: string;
  icon?: SidebarIconName;
  roles?: string[];
  badge?: string | number;
  disabled?: boolean;
  end?: boolean;
  hiddenOnDesktop?: boolean;
  hiddenOnMobile?: boolean;
}

export interface SidebarNavSectionConfig {
  id: string;
  title?: string;
  roles?: string[];
  items: SidebarNavItemConfig[];
}

export interface SidebarNavConfigObject {
  brandTitle?: string;
  mobileBrandTitle?: string;
  items?: SidebarNavItemConfig[];
  sections?: SidebarNavSectionConfig[];
}

export type SidebarNavInput =
  | SidebarNavItemConfig[]
  | SidebarNavSectionConfig[]
  | SidebarNavConfigObject
  | string;

export interface ResolvedSidebarConfig {
  brandTitle: string;
  mobileBrandTitle: string;
  sections: SidebarNavSectionConfig[];
}

export const DEFAULT_SIDEBAR_ITEMS: SidebarNavItemConfig[] = [
  {
    id: 'dashboard',
    label: 'Dashboard',
    href: '/',
    icon: 'home',
    end: true,
  },
  {
    id: 'orders',
    label: 'Pesanan',
    href: '/orders',
    icon: 'package',
  },
  {
    id: 'customers',
    label: 'Pelanggan',
    href: '/customers',
    icon: 'users',
  },
  {
    id: 'price-lists',
    label: 'Daftar Harga',
    href: '/price-lists',
    icon: 'tags',
  },
  {
    id: 'surcharges',
    label: 'Biaya Tambahan',
    href: '/surcharges',
    icon: 'layers',
  },
  {
    id: 'couriers',
    label: 'Kurir',
    href: '/couriers',
    icon: 'truck',
  },
  {
    id: 'shipments',
    label: 'Pengiriman',
    href: '/shipments',
    icon: 'package',
  },
  {
    id: 'cek-ongkir',
    label: 'Cek Ongkir',
    href: '/cek-ongkir',
    icon: 'truck',
  },
  {
    id: 'cek-resi',
    label: 'Cek Resi',
    href: '/cek-resi',
    icon: 'file-text',
  },
  {
    id: 'payments',
    label: 'Keuangan',
    mobileLabel: 'Keuangan & Tagihan',
    href: '/payments',
    icon: 'wallet',
  },
  {
    id: 'payment-gateways',
    label: 'Pembayaran Online',
    mobileLabel: 'Pembayaran Online',
    href: '/payment-gateways',
    icon: 'credit-card',
  },
  {
    id: 'reporting',
    label: 'Reporting',
    mobileLabel: 'Reporting',
    href: '/reporting',
    icon: 'bar-chart',
  },
];

export const DEFAULT_SIDEBAR_CONFIG: SidebarNavConfigObject = {
  brandTitle: 'SewERP',
  mobileBrandTitle: 'SewERP Mobile',
  sections: [
    {
      id: 'main',
      title: 'Utama',
      items: DEFAULT_SIDEBAR_ITEMS.filter((i) => i.id === 'dashboard'),
    },
    {
      id: 'transactions',
      title: 'Transaksi & Pelanggan',
      items: DEFAULT_SIDEBAR_ITEMS.filter((i) =>
        ['orders', 'customers', 'shipments', 'cek-ongkir', 'cek-resi'].includes(i.id)
      ),
    },
    {
      id: 'master',
      title: 'Master Data',
      items: DEFAULT_SIDEBAR_ITEMS.filter((i) =>
        ['price-lists', 'surcharges', 'couriers'].includes(i.id)
      ),
    },
    {
      id: 'finance',
      title: 'Keuangan & Laporan',
      items: DEFAULT_SIDEBAR_ITEMS.filter((i) =>
        ['payments', 'payment-gateways', 'reporting'].includes(i.id)
      ),
    },
  ],
};

function isNavItem(value: unknown): value is SidebarNavItemConfig {
  return (
    typeof value === 'object' &&
    value !== null &&
    typeof (value as SidebarNavItemConfig).id === 'string' &&
    typeof (value as SidebarNavItemConfig).label === 'string' &&
    typeof (value as SidebarNavItemConfig).href === 'string'
  );
}

function isNavSection(value: unknown): value is SidebarNavSectionConfig {
  return (
    typeof value === 'object' &&
    value !== null &&
    typeof (value as SidebarNavSectionConfig).id === 'string' &&
    Array.isArray((value as SidebarNavSectionConfig).items)
  );
}

function hasRoleAccess(allowedRoles: string[] | undefined, userRoles: string[] | undefined): boolean {
  if (!allowedRoles || allowedRoles.length === 0) return true;
  if (!userRoles) return true;
  return allowedRoles.some((role) => userRoles.includes(role));
}

/**
 * Parses and normalizes any supported SidebarNavInput (flat items, grouped sections,
 * full config object, or raw JSON string) and filters items by target posture and roles.
 */
export function resolveSidebarConfig(
  input?: SidebarNavInput,
  options?: { target?: 'desktop' | 'mobile'; userRoles?: string[] }
): ResolvedSidebarConfig {
  let parsed: unknown = input;

  if (typeof input === 'string') {
    try {
      parsed = JSON.parse(input);
    } catch {
      parsed = null;
    }
  }

  let brandTitle = DEFAULT_SIDEBAR_CONFIG.brandTitle ?? 'SewERP';
  let mobileBrandTitle = DEFAULT_SIDEBAR_CONFIG.mobileBrandTitle ?? 'SewERP Mobile';
  // No hardcoded fallback: an empty or missing payload means "no visible menus".
  // The server is the source of truth and filters by permission.
  let rawSections: SidebarNavSectionConfig[] = [];

  if (Array.isArray(parsed)) {
    if (parsed.length === 0) {
      rawSections = [];
    } else if (isNavSection(parsed[0])) {
      rawSections = parsed.filter(isNavSection);
    } else {
      rawSections = [{ id: 'main', items: parsed.filter(isNavItem) }];
    }
  } else if (typeof parsed === 'object' && parsed !== null) {
    const obj = parsed as SidebarNavConfigObject;
    if (typeof obj.brandTitle === 'string') brandTitle = obj.brandTitle;
    if (typeof obj.mobileBrandTitle === 'string') mobileBrandTitle = obj.mobileBrandTitle;
    if (Array.isArray(obj.sections)) {
      rawSections = obj.sections.filter(isNavSection);
    } else if (Array.isArray(obj.items)) {
      rawSections = [{ id: 'main', items: obj.items.filter(isNavItem) }];
    }
  }

  const target = options?.target ?? 'desktop';
  const userRoles = options?.userRoles;

  const sections = rawSections
    .filter((section) => hasRoleAccess(section.roles, userRoles))
    .map((section) => ({
      ...section,
      items: section.items.filter((item) => {
        if (!isNavItem(item)) return false;
        if (target === 'desktop' && item.hiddenOnDesktop) return false;
        if (target === 'mobile' && item.hiddenOnMobile) return false;
        return hasRoleAccess(item.roles, userRoles);
      }),
    }))
    .filter((section) => section.items.length > 0);

  return {
    brandTitle,
    mobileBrandTitle,
    sections,
  };
}
