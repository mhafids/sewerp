import { apiClient } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import type { Menu, MenuAction, MenuSection, Permission, Role, UserProfile, UsersListPayload } from '../types';

export interface UsersListParams {
  status?: string;
  search?: string;
  page?: number;
  per_page?: number;
}

export const iamApi = {
  // Users -------------------------------------------------------------------
  async listUsers(params: UsersListParams = {}): Promise<UsersListPayload> {
    const res = await apiClient<UserProfile[]>(API_ENDPOINTS.USERS, {
      method: 'GET',
      params: {
        status: params.status && params.status !== 'all' ? params.status : undefined,
        search: params.search?.trim() || undefined,
        page: params.page ?? 1,
        per_page: params.per_page ?? 20,
      },
    });
    return {
      data: res.data,
      meta: res.meta ?? { page: 1, per_page: 20, total: res.data.length, total_pages: 1 },
    };
  },

  async approveUser(id: string, roleIds: string[]): Promise<UserProfile> {
    const res = await apiClient<UserProfile>(API_ENDPOINTS.USER_APPROVE(id), {
      method: 'POST',
      body: JSON.stringify({ role_ids: roleIds }),
    });
    return res.data;
  },

  async rejectUser(id: string, reason: string): Promise<UserProfile> {
    const res = await apiClient<UserProfile>(API_ENDPOINTS.USER_REJECT(id), {
      method: 'POST',
      body: JSON.stringify({ reason }),
    });
    return res.data;
  },

  async assignRoles(id: string, roleIds: string[]): Promise<UserProfile> {
    const res = await apiClient<UserProfile>(API_ENDPOINTS.USER_ROLES(id), {
      method: 'PUT',
      body: JSON.stringify({ role_ids: roleIds }),
    });
    return res.data;
  },

  async updateUserStatus(id: string, status: 'active' | 'suspended'): Promise<UserProfile> {
    const res = await apiClient<UserProfile>(API_ENDPOINTS.USER_STATUS(id), {
      method: 'PATCH',
      body: JSON.stringify({ status }),
    });
    return res.data;
  },

  // Roles -------------------------------------------------------------------
  async listRoles(): Promise<Role[]> {
    const res = await apiClient<Role[]>(API_ENDPOINTS.ROLES, { method: 'GET' });
    return res.data;
  },

  async createRole(input: { slug: string; name: string; description?: string }): Promise<Role> {
    const res = await apiClient<Role>(API_ENDPOINTS.ROLES, {
      method: 'POST',
      body: JSON.stringify(input),
    });
    return res.data;
  },

  async updateRole(id: string, input: { name: string; description?: string }): Promise<Role> {
    const res = await apiClient<Role>(API_ENDPOINTS.ROLE_DETAIL(id), {
      method: 'PUT',
      body: JSON.stringify(input),
    });
    return res.data;
  },

  async deleteRole(id: string): Promise<void> {
    await apiClient(API_ENDPOINTS.ROLE_DETAIL(id), { method: 'DELETE' });
  },

  async setRolePermissions(id: string, permissionIds: string[]): Promise<void> {
    await apiClient(API_ENDPOINTS.ROLE_PERMISSIONS(id), {
      method: 'PUT',
      body: JSON.stringify({ permission_ids: permissionIds }),
    });
  },

  async listPermissions(): Promise<Permission[]> {
    const res = await apiClient<Permission[]>(API_ENDPOINTS.PERMISSIONS, { method: 'GET' });
    return res.data;
  },

  // Menus -------------------------------------------------------------------
  async listSections(): Promise<MenuSection[]> {
    const res = await apiClient<MenuSection[]>(API_ENDPOINTS.MENU_SECTIONS, { method: 'GET' });
    return res.data;
  },

  async createSection(input: {
    key: string;
    title: string;
    sort_order: number;
    is_active: boolean;
  }): Promise<MenuSection> {
    const res = await apiClient<MenuSection>(API_ENDPOINTS.MENU_SECTIONS, {
      method: 'POST',
      body: JSON.stringify(input),
    });
    return res.data;
  },

  async updateSection(
    id: string,
    input: { key: string; title: string; sort_order: number; is_active: boolean }
  ): Promise<MenuSection> {
    const res = await apiClient<MenuSection>(API_ENDPOINTS.MENU_SECTION_DETAIL(id), {
      method: 'PUT',
      body: JSON.stringify(input),
    });
    return res.data;
  },

  async deleteSection(id: string): Promise<void> {
    await apiClient(API_ENDPOINTS.MENU_SECTION_DETAIL(id), { method: 'DELETE' });
  },

  async listMenus(): Promise<Menu[]> {
    const res = await apiClient<Menu[]>(API_ENDPOINTS.MENUS, { method: 'GET' });
    return res.data;
  },

  async createMenu(input: {
    section_id: string;
    key: string;
    label: string;
    mobile_label?: string | undefined;
    href: string;
    icon?: string | undefined;
    sort_order: number;
    is_active: boolean;
    permission_id?: string | undefined;
  }): Promise<Menu> {
    const res = await apiClient<Menu>(API_ENDPOINTS.MENUS, {
      method: 'POST',
      body: JSON.stringify(input),
    });
    return res.data;
  },

  async updateMenu(
    id: string,
    input: {
      section_id: string;
      key: string;
      label: string;
      mobile_label?: string | undefined;
      href: string;
      icon?: string | undefined;
      sort_order: number;
      is_active: boolean;
      permission_id?: string | undefined;
    }
  ): Promise<Menu> {
    const res = await apiClient<Menu>(API_ENDPOINTS.MENU_DETAIL(id), {
      method: 'PUT',
      body: JSON.stringify(input),
    });
    return res.data;
  },

  async deleteMenu(id: string): Promise<void> {
    await apiClient(API_ENDPOINTS.MENU_DETAIL(id), { method: 'DELETE' });
  },

  async listActions(menuId: string): Promise<MenuAction[]> {
    const res = await apiClient<MenuAction[]>(API_ENDPOINTS.MENU_ACTIONS(menuId), { method: 'GET' });
    return res.data;
  },

  async createAction(
    menuId: string,
    input: { key: string; label: string; sort_order: number; permission_id: string }
  ): Promise<MenuAction> {
    const res = await apiClient<MenuAction>(API_ENDPOINTS.MENU_ACTIONS(menuId), {
      method: 'POST',
      body: JSON.stringify(input),
    });
    return res.data;
  },

  async updateAction(
    menuId: string,
    actionId: string,
    input: { key: string; label: string; sort_order: number; permission_id: string }
  ): Promise<MenuAction> {
    const res = await apiClient<MenuAction>(API_ENDPOINTS.MENU_ACTION_DETAIL(menuId, actionId), {
      method: 'PUT',
      body: JSON.stringify(input),
    });
    return res.data;
  },

  async deleteAction(menuId: string, actionId: string): Promise<void> {
    await apiClient(API_ENDPOINTS.MENU_ACTION_DETAIL(menuId, actionId), { method: 'DELETE' });
  },
};
