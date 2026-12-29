import { expect, test } from '@playwright/test';

test.beforeEach(async ({ page }) => {
  await page.route('**/api/v1/**', async (route) => {
    await route.fulfill({
      status: 401,
      contentType: 'application/problem+json',
      body: JSON.stringify({ title: 'Unauthorized', status: 401, detail: 'Sesi tidak valid' }),
    });
  });
});

test('login page renders Google login and displays OAuth error query message', async ({ page }) => {
  await page.goto('/login?error=pending');
  await expect(page.getByRole('heading', { name: 'SewERP' })).toBeVisible();
  await expect(page.getByText('Akun Anda masih menunggu persetujuan.')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Masuk dengan Google' })).toBeVisible();
});

test('protected showcase route redirects unauthenticated users to login', async ({ page }) => {
  await page.goto('/_showcase/protected');
  await expect(page).toHaveURL(/\/login$/);
  await expect(page.getByRole('button', { name: 'Masuk dengan Google' })).toBeVisible();
  await expect(page.getByText('Secret')).toHaveCount(0);
});

test('role-protected showcase route denies unauthorized role with 403 page', async ({ page }) => {
  await page.goto('/_showcase/role-owner');
  await expect(page).toHaveURL(/\/403$/);
  await expect(page.getByText('Akses Ditolak (403)')).toBeVisible();
});

test('print showcase renders static SPK content', async ({ page }) => {
  await page.goto('/_showcase/print');
  await expect(page.getByText('SPK #1ZTI8TUUYR')).toBeVisible();
  await expect(page.getByText('Kaos Combed 30s — 60 Pcs')).toBeVisible();
});
