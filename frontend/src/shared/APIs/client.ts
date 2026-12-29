import { ProblemDetails, ProblemDetailsException, ApiResponse } from './types';
import { API_ENDPOINTS } from './endpoints';

// Token kept in-memory
let inMemoryAccessToken: string | null = null;
let refreshPromise: Promise<string | null> | null = null;

export function setAccessToken(token: string | null) {
  inMemoryAccessToken = token;
}

export function getAccessToken(): string | null {
  return inMemoryAccessToken;
}

// Generate RFC 9562 UUIDv7 for Idempotency-Key
export function generateIdempotencyKey(): string {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  const ts = BigInt(Date.now());
  bytes[0] = Number((ts >> 40n) & 0xffn);
  bytes[1] = Number((ts >> 32n) & 0xffn);
  bytes[2] = Number((ts >> 24n) & 0xffn);
  bytes[3] = Number((ts >> 16n) & 0xffn);
  bytes[4] = Number((ts >> 8n) & 0xffn);
  bytes[5] = Number(ts & 0xffn);
  bytes[6] = ((bytes[6] ?? 0) & 0x0f) | 0x70;
  bytes[8] = ((bytes[8] ?? 0) & 0x3f) | 0x80;
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

type RequestOptions = Omit<RequestInit, 'headers' | 'body'> & {
  headers?: HeadersInit | undefined;
  body?: BodyInit | null | undefined;
  requiresAuth?: boolean | undefined;
  idempotent?: boolean | undefined;
  params?: Record<string, string | number | boolean | undefined> | undefined;
};

export async function apiClient<T>(url: string, options: RequestOptions = {}): Promise<ApiResponse<T>> {
  const { requiresAuth = true, idempotent = false, params, body, ...customConfig } = options;

  let finalUrl = url;
  if (params) {
    const searchParams = new URLSearchParams();
    Object.entries(params).forEach(([key, val]) => {
      if (val !== undefined && val !== null) {
        searchParams.append(key, String(val));
      }
    });
    const qs = searchParams.toString();
    if (qs) {
      finalUrl += (finalUrl.includes('?') ? '&' : '?') + qs;
    }
  }

  const headers = new Headers(customConfig.headers || {});
  if (!headers.has('Content-Type') && !(body instanceof FormData)) {
    headers.set('Content-Type', 'application/json');
  }

  if (requiresAuth && inMemoryAccessToken) {
    headers.set('Authorization', `Bearer ${inMemoryAccessToken}`);
  }

  if (idempotent && !headers.has('Idempotency-Key')) {
    headers.set('Idempotency-Key', generateIdempotencyKey());
  }

  let response: Response;
  try {
    const requestInit: RequestInit = {
      ...customConfig,
      headers,
      ...(body !== undefined ? { body } : {}),
    };
    response = await fetch(finalUrl, requestInit);
  } catch {
    throw new ProblemDetailsException({
      title: 'Kesalahan Jaringan',
      status: 0,
      detail: 'Gagal menghubungi server. Periksa koneksi internet Anda.',
    });
  }

  // Handle 401 Unauthorized via Mutex Refresh Queue
  if (response.status === 401 && requiresAuth) {
    let newToken: string | null;
    try {
      if (!refreshPromise) {
        refreshPromise = executeRefreshToken().finally(() => {
          refreshPromise = null;
        });
      }
      newToken = await refreshPromise;
    } catch {
      newToken = null;
    }

    if (newToken) {
      headers.set('Authorization', `Bearer ${newToken}`);
      try {
        const retryInit: RequestInit = {
          ...customConfig,
          headers,
          ...(body !== undefined ? { body } : {}),
        };
        const retryResponse = await fetch(finalUrl, retryInit);
        return await handleResponse<T>(retryResponse);
      } catch (err) {
        if (err instanceof ProblemDetailsException) throw err;
        throw new ProblemDetailsException({
          title: 'Kesalahan Jaringan',
          status: 0,
          detail: 'Gagal menghubungi server. Periksa koneksi internet Anda.',
        });
      }
    }

    setAccessToken(null);
    if (typeof window !== 'undefined') {
      window.dispatchEvent(new CustomEvent('sewerp:logout'));
    }
  }

  return handleResponse<T>(response);
}

async function executeRefreshToken(): Promise<string | null> {
  try {
    const res = await fetch(API_ENDPOINTS.REFRESH, {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
    });
    if (!res.ok) {
      setAccessToken(null);
      return null;
    }
    const data = await res.json();
    const token = data?.data?.tokens?.access_token || null;
    setAccessToken(token);
    return token;
  } catch {
    setAccessToken(null);
    return null;
  }
}

async function handleResponse<T>(response: Response): Promise<ApiResponse<T>> {
  if (response.status === 204) {
    return { data: {} as T };
  }

  const contentType = response.headers.get('content-type') || '';
  if (contentType.includes('application/json') || contentType.includes('application/problem+json')) {
    const raw = await response.text();
    let json: Record<string, unknown> | null;
    try {
      json = raw ? (JSON.parse(raw) as Record<string, unknown>) : null;
    } catch {
      throw new ProblemDetailsException({
        title: 'Respons Tidak Valid',
        status: response.status,
        detail: 'Respons server bukan JSON yang valid.',
      });
    }

    if (!response.ok) {
      const body = json ?? {};
      const problem: ProblemDetails = {
        title: typeof body['title'] === 'string' ? body['title'] : 'Error Permintaan',
        status: typeof body['status'] === 'number' ? body['status'] : response.status,
        detail:
          typeof body['detail'] === 'string'
            ? body['detail']
            : typeof body['message'] === 'string'
              ? body['message']
              : undefined,
        code: typeof body['code'] === 'string' ? body['code'] : undefined,
        invalid_params: Array.isArray(body['invalid_params'])
          ? (body['invalid_params'] as ProblemDetails['invalid_params'])
          : undefined,
      };
      throw new ProblemDetailsException(problem);
    }

    if (!json) {
      throw new ProblemDetailsException({
        title: 'Respons Tidak Valid',
        status: response.status,
        detail: 'Respons JSON dari server kosong.',
      });
    }
    return json as unknown as ApiResponse<T>;
  }

  if (!response.ok) {
    const text = await response.text();
    throw new ProblemDetailsException({
      title: 'Terjadi Kesalahan',
      status: response.status,
      detail: text || response.statusText,
    });
  }

  // Non-json response (like text/html)
  const text = await response.text();
  return { data: text as unknown as T };
}
