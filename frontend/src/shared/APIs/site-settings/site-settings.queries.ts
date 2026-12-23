import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import {
  deleteSiteLogo,
  fetchPublicSiteSettings,
  fetchSiteSettings,
  updateSiteSettings,
  uploadSiteLogo,
} from './site-settings.api';
import type {
  SiteLogoVariant,
  SiteSettings,
  UpdateSiteSettingsInput,
} from './site-settings.types';

export const SITE_SETTINGS_QUERY_KEYS = {
  public: ['site-settings', 'public'] as const,
  admin: ['site-settings', 'admin'] as const,
};

export function createPublicSiteSettingsQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: SITE_SETTINGS_QUERY_KEYS.public,
      queryFn: fetchPublicSiteSettings,
      staleTime: 60_000,
      retry: 1,
    }),
    () => client
  );
}

export function createSiteSettingsQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: SITE_SETTINGS_QUERY_KEYS.admin,
      queryFn: fetchSiteSettings,
    }),
    () => client
  );
}

function syncSettingsCaches(client: QueryClient, data: SiteSettings) {
  client.setQueryData(SITE_SETTINGS_QUERY_KEYS.admin, data);
  client.setQueryData(SITE_SETTINGS_QUERY_KEYS.public, data);
  void client.invalidateQueries({ queryKey: ['site-settings'] });
}

export function createUpdateSiteSettingsMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (input: UpdateSiteSettingsInput) => updateSiteSettings(input),
      onSuccess: (data) => syncSettingsCaches(client, data),
    }),
    () => client
  );
}

export function createUploadSiteLogoMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ variant, file }: { variant: SiteLogoVariant; file: File }) =>
        uploadSiteLogo(variant, file),
      onSuccess: (data) => syncSettingsCaches(client, data),
    }),
    () => client
  );
}

export function createDeleteSiteLogoMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (variant: SiteLogoVariant) => deleteSiteLogo(variant),
      onSuccess: (data) => syncSettingsCaches(client, data),
    }),
    () => client
  );
}
