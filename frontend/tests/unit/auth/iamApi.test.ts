import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('@/shared/APIs/client', () => ({
  apiClient: vi.fn(),
}));

import { apiClient } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import { iamApi } from '@/modules/auth/services/iam.api';

const apiClientMock = vi.mocked(apiClient);

describe('iamApi', () => {
  beforeEach(() => {
    apiClientMock.mockReset();
  });

  it('listUsers normalizes params and fills default pagination meta', async () => {
    apiClientMock.mockResolvedValueOnce({ data: [{ id: 'u1' }] as never });
    const result = await iamApi.listUsers({
      status: 'all',
      search: '  budi  ',
      page: 2,
      per_page: 10,
    });
    expect(apiClientMock).toHaveBeenCalledWith(API_ENDPOINTS.USERS, {
      method: 'GET',
      params: { status: undefined, search: 'budi', page: 2, per_page: 10 },
    });
    expect(result).toEqual({
      data: [{ id: 'u1' }],
      meta: { page: 1, per_page: 20, total: 1, total_pages: 1 },
    });

    apiClientMock.mockResolvedValueOnce({
      data: [] as never,
      meta: { page: 2, per_page: 5, total: 8, total_pages: 2 },
    });
    const withMeta = await iamApi.listUsers();
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.USERS, {
      method: 'GET',
      params: { status: undefined, search: undefined, page: 1, per_page: 20 },
    });
    expect(withMeta.meta).toEqual({ page: 2, per_page: 5, total: 8, total_pages: 2 });
  });

  it('user mutations call expected endpoints, methods, and payloads', async () => {
    apiClientMock.mockResolvedValue({ data: { id: 'u1' } as never });
    await iamApi.approveUser('u1', ['r1']);
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.USER_APPROVE('u1'), {
      method: 'POST',
      body: JSON.stringify({ role_ids: ['r1'] }),
    });
    await iamApi.rejectUser('u1', 'data salah');
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.USER_REJECT('u1'), {
      method: 'POST',
      body: JSON.stringify({ reason: 'data salah' }),
    });
    await iamApi.assignRoles('u1', ['r2']);
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.USER_ROLES('u1'), {
      method: 'PUT',
      body: JSON.stringify({ role_ids: ['r2'] }),
    });
    await iamApi.updateUserStatus('u1', 'suspended');
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.USER_STATUS('u1'), {
      method: 'PATCH',
      body: JSON.stringify({ status: 'suspended' }),
    });
  });

  it('role/permission/menu/section/action CRUD calls correct endpoints', async () => {
    apiClientMock.mockResolvedValue({ data: [] as never });
    await iamApi.listRoles();
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.ROLES, { method: 'GET' });
    await iamApi.createRole({ slug: 'admin', name: 'Admin' });
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.ROLES, {
      method: 'POST',
      body: JSON.stringify({ slug: 'admin', name: 'Admin' }),
    });
    await iamApi.updateRole('r1', { name: 'Baru' });
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.ROLE_DETAIL('r1'), {
      method: 'PUT',
      body: JSON.stringify({ name: 'Baru' }),
    });
    await iamApi.deleteRole('r1');
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.ROLE_DETAIL('r1'), { method: 'DELETE' });
    await iamApi.setRolePermissions('r1', ['p1']);
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.ROLE_PERMISSIONS('r1'), {
      method: 'PUT',
      body: JSON.stringify({ permission_ids: ['p1'] }),
    });
    await iamApi.listPermissions();
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.PERMISSIONS, { method: 'GET' });

    await iamApi.listSections();
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_SECTIONS, { method: 'GET' });
    await iamApi.createSection({ key: 's', title: 'S', sort_order: 1, is_active: true });
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_SECTIONS, {
      method: 'POST',
      body: JSON.stringify({ key: 's', title: 'S', sort_order: 1, is_active: true }),
    });
    await iamApi.updateSection('sec1', { key: 's', title: 'S2', sort_order: 2, is_active: false });
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_SECTION_DETAIL('sec1'), {
      method: 'PUT',
      body: JSON.stringify({ key: 's', title: 'S2', sort_order: 2, is_active: false }),
    });
    await iamApi.deleteSection('sec1');
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_SECTION_DETAIL('sec1'), {
      method: 'DELETE',
    });

    await iamApi.listMenus();
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENUS, { method: 'GET' });
    const menuInput = {
      section_id: 'sec1',
      key: 'orders',
      label: 'Pesanan',
      href: '/orders',
      sort_order: 1,
      is_active: true,
    };
    await iamApi.createMenu(menuInput);
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENUS, {
      method: 'POST',
      body: JSON.stringify(menuInput),
    });
    await iamApi.updateMenu('m1', menuInput);
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_DETAIL('m1'), {
      method: 'PUT',
      body: JSON.stringify(menuInput),
    });
    await iamApi.deleteMenu('m1');
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_DETAIL('m1'), { method: 'DELETE' });

    await iamApi.listActions('m1');
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_ACTIONS('m1'), { method: 'GET' });
    const actionInput = { key: 'create', label: 'Buat', sort_order: 1, permission_id: 'p1' };
    await iamApi.createAction('m1', actionInput);
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_ACTIONS('m1'), {
      method: 'POST',
      body: JSON.stringify(actionInput),
    });
    await iamApi.updateAction('m1', 'a1', actionInput);
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_ACTION_DETAIL('m1', 'a1'), {
      method: 'PUT',
      body: JSON.stringify(actionInput),
    });
    await iamApi.deleteAction('m1', 'a1');
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MENU_ACTION_DETAIL('m1', 'a1'), {
      method: 'DELETE',
    });
  });

  it('propagates API failures without swallowing errors', async () => {
    const error = new Error('forbidden');
    apiClientMock.mockRejectedValueOnce(error);
    await expect(iamApi.listUsers()).rejects.toThrow('forbidden');
    apiClientMock.mockRejectedValueOnce(error);
    await expect(iamApi.deleteMenu('m1')).rejects.toThrow('forbidden');
  });
});
