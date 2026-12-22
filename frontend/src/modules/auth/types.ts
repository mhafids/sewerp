export type UserStatus = 'pending' | 'active' | 'rejected' | 'suspended';

export interface RoleSummary {
  id: string;
  slug: string;
  name: string;
  is_owner: boolean;
}

export interface UserProfile {
  id: string;
  email: string;
  full_name: string;
  avatar_url: string;
  status: UserStatus;
  is_owner: boolean;
  roles: RoleSummary[];
  permissions: string[];
  created_at: string;
}

export interface Tokens {
  access_token: string;
  refresh_token?: string;
  token_type: string;
  expires_in_seconds: number;
}

export interface AuthPayload {
  tokens: Tokens;
  user: UserProfile;
}

export interface Permission {
  id: string;
  code: string;
  name: string;
  description?: string;
  kind: 'menu' | 'action' | 'api';
}

export interface Role {
  id: string;
  slug: string;
  name: string;
  description?: string;
  is_owner: boolean;
  is_system: boolean;
  permissions: Permission[];
  created_at: string;
}

export interface MenuSection {
  id: string;
  key: string;
  title: string;
  sort_order: number;
  is_active: boolean;
}

export interface MenuAction {
  id: string;
  key: string;
  label: string;
  sort_order: number;
  permission: string;
}

export interface Menu {
  id: string;
  section_id: string;
  key: string;
  label: string;
  mobile_label?: string;
  href: string;
  icon?: string;
  sort_order: number;
  is_active: boolean;
  permission_id?: string;
  actions: MenuAction[];
}

export interface UsersListPayload {
  data: UserProfile[];
  meta: {
    page: number;
    per_page: number;
    total: number;
    total_pages: number;
  };
}
